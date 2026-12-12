// Package proxy makes the small files that leave the Mac for AI analysis and
// that the review page streams. Originals are never modified, and every proxy
// is stripped of metadata (GPS included) because proxies go to cloud APIs.
package proxy

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"mapsandsky/internal/config"
	"mapsandsky/internal/media"
	"mapsandsky/internal/store"
)

const (
	KindVideo        = "video_720"
	KindContactSheet = "contact_sheet"
	KindPhoto        = "photo_1600"

	videoShortSide = 720
	videoFPS       = 30
	photoLongSide  = 1600
	sheetTileWidth = 320
	sheetMaxTiles  = 60
	sheetCols      = 6
)

// Builder makes proxies for one asset at a time.
type Builder struct {
	Cfg   config.Config
	Store store.Store
	Log   *slog.Logger

	once      sync.Once
	hasZscale bool
}

// Build makes all proxies for the asset and marks it PROXY_READY.
func (b *Builder) Build(ctx context.Context, assetID int64) error {
	a, err := b.Store.GetAsset(ctx, assetID)
	if err != nil {
		return fmt.Errorf("asset %d: %w", assetID, err)
	}
	if a.State == store.StateDuplicate {
		return nil
	}
	dir := filepath.Join(b.Cfg.ProxiesDir(), fmt.Sprint(a.ID))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	switch a.Kind {
	case "video":
		err = b.video(ctx, a, dir)
	case "photo":
		err = b.photo(ctx, a, dir)
	default:
		err = fmt.Errorf("unknown asset kind %q", a.Kind)
	}
	if err != nil {
		return err
	}
	return b.Store.SetAssetState(ctx, a.ID, store.StateProxyReady)
}

// VideoArgs builds the FFmpeg command for a 720p constant-frame-rate proxy.
// CFR plus starting at the original's first frame means proxy time t maps to
// original time t + StartTimeS, which keeps AI timestamps usable on originals.
// audioStream is the source stream index of the audio track to keep (from
// media.Probe), or -1 for a silent proxy.
func VideoArgs(src, dst, encoder string, hdr, tonemap bool, audioStream int) []string {
	vf := []string{
		// Short side to 720, never upscaling; FFmpeg has already applied rotation.
		fmt.Sprintf("scale=w='if(gte(iw,ih),-2,min(%[1]d,iw))':h='if(gte(iw,ih),min(%[1]d,ih),-2)'", videoShortSide),
	}
	if hdr && tonemap {
		// HLG/PQ to SDR so colours look right to the model and on the review page.
		vf = append(vf, "zscale=t=linear:npl=100", "format=gbrpf32le", "zscale=p=bt709",
			"tonemap=tonemap=hable:desat=0", "zscale=t=bt709:m=bt709:r=tv")
	}
	vf = append(vf, "format=yuv420p")
	args := []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-y", "-i", src,
		"-map", "0:v:0"}
	if audioStream >= 0 {
		args = append(args, "-map", fmt.Sprintf("0:%d", audioStream))
	}
	args = append(args,
		"-vf", strings.Join(vf, ","),
		"-fps_mode", "cfr", "-r", fmt.Sprint(videoFPS),
		"-c:v", encoder)
	switch encoder {
	case "h264_videotoolbox":
		args = append(args, "-b:v", "2500k", "-allow_sw", "1")
	case "libx264":
		args = append(args, "-preset", "veryfast", "-crf", "26")
	}
	if audioStream >= 0 {
		args = append(args, "-c:a", "aac", "-b:a", "96k", "-ac", "1")
	}
	args = append(args,
		"-map_metadata", "-1", "-map_chapters", "-1",
		"-movflags", "+faststart", dst)
	return args
}

// SheetLayout picks one tile every IntervalS seconds, at most sheetMaxTiles.
type SheetLayout struct {
	IntervalS int `json:"interval_s"`
	Tiles     int `json:"tiles"`
	Cols      int `json:"cols"`
	Rows      int `json:"rows"`
	TileWidth int `json:"tile_width"`
}

// Layout returns the contact-sheet grid for a clip of the given duration.
// Tile i shows the frame nearest to i*IntervalS seconds of proxy time.
func Layout(durationS float64) SheetLayout {
	if durationS <= 0 {
		durationS = 1
	}
	interval := int(math.Max(1, math.Ceil(durationS/sheetMaxTiles)))
	tiles := int(math.Max(1, math.Ceil(durationS/float64(interval))))
	cols := min(sheetCols, tiles)
	rows := (tiles + cols - 1) / cols
	return SheetLayout{IntervalS: interval, Tiles: tiles, Cols: cols, Rows: rows, TileWidth: sheetTileWidth}
}

func sheetArgs(src, dst string, l SheetLayout) []string {
	vf := fmt.Sprintf("fps=1/%d,scale=%d:-2,tile=%dx%d:padding=4:color=black",
		l.IntervalS, l.TileWidth, l.Cols, l.Rows)
	return []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-y", "-i", src,
		"-vf", vf, "-frames:v", "1", "-q:v", "4", "-map_metadata", "-1", dst}
}

// PhotoArgs scales to a 1600 px long side. FFmpeg applies the EXIF
// orientation and writes no metadata, so the proxy is upright and GPS-free.
func PhotoArgs(src, dst string) []string {
	vf := fmt.Sprintf("scale=w='if(gte(iw,ih),min(%[1]d,iw),-2)':h='if(gte(iw,ih),-2,min(%[1]d,ih))'", photoLongSide)
	return []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-y", "-i", src,
		"-vf", vf, "-frames:v", "1", "-q:v", "3", "-map_metadata", "-1", dst}
}

func (b *Builder) video(ctx context.Context, a *store.Asset, dir string) error {
	src := b.Cfg.Abs(a.Path)
	dst := filepath.Join(dir, KindVideo+".mp4")
	hdr := a.ColorTransfer == "arib-std-b67" || a.ColorTransfer == "smpte2084"
	tm := hdr && b.zscaleAvailable(ctx)
	if hdr && !tm {
		b.Log.Warn("HDR source but FFmpeg lacks zscale; proxy colours will look flat", "asset", a.ID)
	}
	// Probe the original again to pick an audio track FFmpeg can decode.
	sp, err := media.Probe(ctx, b.Cfg.FFprobeBin, src)
	if err != nil {
		return fmt.Errorf("probe original: %w", err)
	}
	if !sp.HasAudio {
		b.Log.Info("no decodable audio track; proxy will be silent", "asset", a.ID)
	}
	if err := runAtomic(ctx, b.Cfg.FFmpegBin, dst, func(tmp string) []string {
		return VideoArgs(src, tmp, b.Cfg.VideoEncoder, hdr, tm, sp.AudioStream)
	}); err != nil {
		return fmt.Errorf("video proxy: %w", err)
	}
	p, err := media.Probe(ctx, b.Cfg.FFprobeBin, dst)
	if err != nil {
		return fmt.Errorf("probe proxy: %w", err)
	}
	params, _ := json.Marshal(map[string]any{"encoder": b.Cfg.VideoEncoder, "tonemapped": tm,
		"source_fps": a.FPS, "short_side": videoShortSide})
	if err := b.Store.UpsertProxy(ctx, &store.Proxy{AssetID: a.ID, Kind: KindVideo, Path: b.rel(dst),
		Width: p.Width, Height: p.Height, FPS: p.FPS, TimeOffsetS: a.StartTimeS, ParamsJSON: string(params)}); err != nil {
		return err
	}

	l := Layout(p.DurationS)
	sheet := filepath.Join(dir, KindContactSheet+".jpg")
	if err := runAtomic(ctx, b.Cfg.FFmpegBin, sheet, func(tmp string) []string {
		return sheetArgs(dst, tmp, l)
	}); err != nil {
		return fmt.Errorf("contact sheet: %w", err)
	}
	lj, _ := json.Marshal(l)
	return b.Store.UpsertProxy(ctx, &store.Proxy{AssetID: a.ID, Kind: KindContactSheet, Path: b.rel(sheet),
		Width: l.Cols * l.TileWidth, TimeOffsetS: a.StartTimeS, ParamsJSON: string(lj)})
}

func (b *Builder) photo(ctx context.Context, a *store.Asset, dir string) error {
	src := b.Cfg.Abs(a.Path)
	ext := strings.ToLower(filepath.Ext(src))
	input := src
	// FFmpeg's HEIC support varies by build; on macOS let sips decode HEIC
	// to a full-size JPEG first (it keeps the EXIF orientation tag).
	if (ext == ".heic" || ext == ".heif") && runtime.GOOS == "darwin" {
		tmp := filepath.Join(dir, "decode.tmp.jpg")
		defer os.Remove(tmp)
		if _, err := media.Run(ctx, b.Cfg.SipsBin, "-s", "format", "jpeg", src, "--out", tmp); err != nil {
			return fmt.Errorf("sips decode: %w", err)
		}
		input = tmp
	}
	dst := filepath.Join(dir, KindPhoto+".jpg")
	if err := runAtomic(ctx, b.Cfg.FFmpegBin, dst, func(tmp string) []string {
		return PhotoArgs(input, tmp)
	}); err != nil {
		return fmt.Errorf("photo proxy: %w", err)
	}
	return b.Store.UpsertProxy(ctx, &store.Proxy{AssetID: a.ID, Kind: KindPhoto, Path: b.rel(dst),
		ParamsJSON: fmt.Sprintf(`{"long_side":%d}`, photoLongSide)})
}

func (b *Builder) rel(abs string) string {
	r, err := b.Cfg.Rel(abs)
	if err != nil {
		return abs
	}
	return r
}

func (b *Builder) zscaleAvailable(ctx context.Context) bool {
	b.once.Do(func() {
		out, err := media.Run(ctx, b.Cfg.FFmpegBin, "-hide_banner", "-filters")
		b.hasZscale = err == nil && strings.Contains(string(out), " zscale ")
	})
	return b.hasZscale
}

// runAtomic writes to a temp name and renames on success, so a crash never
// leaves a half-written proxy that looks complete.
func runAtomic(ctx context.Context, ffmpeg, dst string, args func(tmp string) []string) error {
	ext := filepath.Ext(dst)
	tmp := strings.TrimSuffix(dst, ext) + ".tmp" + ext
	if _, err := media.Run(ctx, ffmpeg, args(tmp)...); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

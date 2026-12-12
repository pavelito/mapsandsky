// Package ingest copies new items from the Photos album into the media root,
// records them, and queues proxy jobs. Re-running is safe: items already in
// the database are skipped, and anything that failed is retried next run.
package ingest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"mapsandsky/internal/config"
	"mapsandsky/internal/media"
	"mapsandsky/internal/photos"
	"mapsandsky/internal/store"
)

const sourcePhotos = "photos"

var videoExts = map[string]bool{".mov": true, ".mp4": true, ".m4v": true}

// sidecarExts are written by Photos or osxphotos next to media; never assets.
var sidecarExts = map[string]bool{".aae": true, ".xmp": true, ".json": true}

// Prober probes video files; media.Probe in production.
type Prober func(ctx context.Context, path string) (*media.ProbeResult, error)

// Ingester runs one ingest pass.
type Ingester struct {
	Cfg     config.Config
	Store   store.Store
	Library photos.Library
	Probe   Prober
	Log     *slog.Logger
}

// Result summarises a pass.
type Result struct {
	Found, New, Duplicates, Failed, Skipped int
}

// Run queries the album, exports new items and records them.
func (in *Ingester) Run(ctx context.Context) (Result, error) {
	var res Result
	if err := in.Cfg.EnsureDirs(); err != nil {
		return res, err
	}
	runID, err := in.Store.StartIngestRun(ctx, in.Cfg.Album)
	if err != nil {
		return res, err
	}
	runErr := in.run(ctx, runID, &res)
	fin := store.IngestRun{ID: runID, Album: in.Cfg.Album, Found: res.Found, New: res.New,
		Duplicates: res.Duplicates, Failed: res.Failed}
	if runErr != nil {
		fin.Error = runErr.Error()
	}
	if err := in.Store.FinishIngestRun(context.WithoutCancel(ctx), fin); err != nil && runErr == nil {
		runErr = err
	}
	return res, runErr
}

func (in *Ingester) run(ctx context.Context, runID int64, res *Result) error {
	recs, err := in.Library.Query(ctx, in.Cfg.Album)
	if err != nil {
		return fmt.Errorf("query album %q: %w", in.Cfg.Album, err)
	}
	res.Found = len(recs)
	if len(recs) == 0 {
		in.Log.Warn("album is empty or missing", "album", in.Cfg.Album)
		return nil
	}
	known, err := in.Store.KnownSourceIDs(ctx, sourcePhotos)
	if err != nil {
		return err
	}
	var todo []photos.Record
	for _, r := range recs {
		if known[r.UUID] {
			res.Skipped++
			continue
		}
		todo = append(todo, r)
	}
	in.Log.Info("album scanned", "album", in.Cfg.Album, "found", res.Found, "new", len(todo))
	if len(todo) == 0 {
		return nil
	}

	staging := filepath.Join(in.Cfg.StagingDir(), fmt.Sprintf("run-%d", runID))
	if err := os.MkdirAll(staging, 0o755); err != nil {
		return err
	}
	// staging is our own scratch directory under the media root.
	defer os.RemoveAll(staging)

	batch := in.Cfg.ExportBatch
	if batch <= 0 {
		batch = 25
	}
	for start := 0; start < len(todo); start += batch {
		if err := ctx.Err(); err != nil {
			return err
		}
		end := min(start+batch, len(todo))
		chunk := todo[start:end]
		uuids := make([]string, len(chunk))
		for i, r := range chunk {
			uuids[i] = r.UUID
		}
		in.Log.Info("exporting", "items", len(chunk), "from", start+1, "to", end)
		// A batch can partly succeed (e.g. one item fails to download), so
		// record whatever landed and let missing items retry next run.
		if err := in.Library.Export(ctx, staging, uuids); err != nil {
			in.Log.Warn("export batch reported an error; keeping what was exported", "err", err)
		}
		for _, r := range chunk {
			outcome, err := in.importOne(ctx, staging, r)
			switch {
			case err != nil:
				res.Failed++
				in.Log.Warn("item not ingested; will retry next run", "uuid", r.UUID,
					"file", r.OriginalFilename, "err", err)
			case outcome == outcomeDuplicate:
				res.Duplicates++
			default:
				res.New++
			}
		}
	}
	return nil
}

type outcome int

const (
	outcomeNew outcome = iota
	outcomeDuplicate
)

func (in *Ingester) importOne(ctx context.Context, staging string, r photos.Record) (outcome, error) {
	src, edited, err := pickExported(staging, r.UUID)
	if err != nil {
		return 0, err
	}
	fi, err := os.Stat(src)
	if err != nil {
		return 0, err
	}
	sum, err := hashFile(src)
	if err != nil {
		return 0, err
	}
	ext := strings.ToLower(filepath.Ext(src))
	a := &store.Asset{
		Source:           sourcePhotos,
		SourceID:         r.UUID,
		SHA256:           sum,
		Kind:             "photo",
		OriginalFilename: r.OriginalFilename,
		IsEdited:         edited,
		CapturedAt:       r.Date,
		Latitude:         r.Latitude,
		Longitude:        r.Longitude,
		Width:            r.Width,
		Height:           r.Height,
		Bytes:            fi.Size(),
		State:            store.StateIngested,
		MetadataJSON:     string(r.Raw),
	}
	if r.IsMovie || videoExts[ext] {
		a.Kind = "video"
	}

	// Same bytes already ingested under another Photos item: record the link,
	// keep no second copy, queue no work.
	if prev, err := in.Store.AssetBySHA(ctx, sum); err == nil {
		a.State = store.StateDuplicate
		a.DuplicateOf = &prev.ID
		a.Path = prev.Path
		if _, err := in.Store.InsertAsset(ctx, a); err != nil {
			return 0, err
		}
		in.Log.Info("duplicate content", "uuid", r.UUID, "same_as_asset", prev.ID)
		return outcomeDuplicate, nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return 0, err
	}

	if a.Kind == "video" {
		p, err := in.Probe(ctx, src)
		if err != nil {
			return 0, fmt.Errorf("probe: %w", err)
		}
		a.DurationS, a.FPS, a.Rotation = p.DurationS, p.FPS, p.Rotation
		a.Codec, a.ColorTransfer, a.StartTimeS = p.Codec, p.ColorTransfer, p.StartTimeS
		a.Width, a.Height = p.Width, p.Height
	}

	dest, err := in.destPath(r, ext)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return 0, err
	}
	if err := moveFile(src, dest); err != nil {
		return 0, err
	}
	rel, err := in.Cfg.Rel(dest)
	if err != nil {
		return 0, err
	}
	a.Path = rel
	id, err := in.Store.InsertAsset(ctx, a)
	if err != nil {
		os.Remove(dest) // our own copy; the Photos library is untouched
		return 0, err
	}
	if err := in.Store.EnqueueJob(ctx, store.JobProxy, id); err != nil {
		return 0, err
	}
	in.Log.Info("ingested", "asset", id, "kind", a.Kind, "file", r.OriginalFilename, "edited", edited)
	return outcomeNew, nil
}

// destPath files originals by capture month: originals/2026/02/<uuid>.<ext>.
func (in *Ingester) destPath(r photos.Record, ext string) (string, error) {
	t, err := time.Parse(time.RFC3339Nano, r.Date)
	sub := "undated"
	if err == nil {
		sub = filepath.Join(t.Format("2006"), t.Format("01"))
	}
	return filepath.Join(in.Cfg.OriginalsDir(), sub, r.UUID+ext), nil
}

// pickExported finds the file osxphotos wrote for uuid. With
// --filename {uuid} it is "<uuid>.<ext>", or "<uuid>_edited.<ext>" for an
// edited rendition, which is preferred.
func pickExported(dir, uuid string) (path string, edited bool, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false, err
	}
	var candidates []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !(strings.HasPrefix(name, uuid+".") || strings.HasPrefix(name, uuid+"_")) {
			continue
		}
		if sidecarExts[strings.ToLower(filepath.Ext(name))] {
			continue
		}
		candidates = append(candidates, name)
	}
	if len(candidates) == 0 {
		return "", false, fmt.Errorf("no exported file (original may not have downloaded from iCloud)")
	}
	sort.Strings(candidates)
	for _, c := range candidates {
		if strings.Contains(strings.ToLower(c), "_edited") {
			return filepath.Join(dir, c), true, nil
		}
	}
	return filepath.Join(dir, candidates[0]), false, nil
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// moveFile renames, falling back to copy+remove across volumes (e.g. when
// MAS_ROOT is on an external SSD but staging is not).
func moveFile(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return err
	}
	return os.Remove(src)
}

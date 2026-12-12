package ingest_test

import (
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"mapsandsky/internal/config"
	"mapsandsky/internal/ingest"
	"mapsandsky/internal/media"
	"mapsandsky/internal/photos"
	"mapsandsky/internal/proxy"
	"mapsandsky/internal/store"
	"mapsandsky/internal/store/storetest"
	"mapsandsky/internal/worker"
)

// fakeLibrary stands in for osxphotos: each UUID maps to the files that an
// export would write, named the way --filename {uuid} names them.
type fakeLibrary struct {
	recs    []photos.Record
	exports map[string][]string // uuid -> source files to copy as <uuid><suffix><ext>
	calls   int
}

func (f *fakeLibrary) Query(context.Context, string) ([]photos.Record, error) { return f.recs, nil }

func (f *fakeLibrary) Export(_ context.Context, dest string, uuids []string) error {
	f.calls++
	for _, u := range uuids {
		for _, src := range f.exports[u] {
			name := u + filepath.Ext(src)
			if strings.Contains(filepath.Base(src), "edited") {
				name = u + "_edited" + filepath.Ext(src)
			}
			if err := copyFile(src, filepath.Join(dest, name)); err != nil {
				return err
			}
		}
	}
	return nil
}

func TestIngestAndProxy(t *testing.T) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}
	fp, _ := exec.LookPath("ffprobe")
	ctx := context.Background()
	dir := t.TempDir()

	clip := filepath.Join(dir, "clip.mp4")
	run(t, ff, "-nostdin", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc=size=1920x1080:rate=24",
		"-f", "lavfi", "-i", "sine=frequency=440", "-t", "4", "-c:v", "libx264", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-metadata", "location=+45.4479+006.9806/", "-shortest", clip)
	photo := filepath.Join(dir, "photo.jpg")
	edited := filepath.Join(dir, "photo-edited.jpg")
	other := filepath.Join(dir, "other.jpg")
	writeJPEG(t, photo, 2400, 1200, color.RGBA{200, 30, 30, 255})
	writeJPEG(t, edited, 2400, 1200, color.RGBA{30, 200, 30, 255})
	writeJPEG(t, other, 800, 1200, color.RGBA{30, 30, 200, 255})

	lat, lon := 45.4479, 6.9806
	lib := &fakeLibrary{
		recs: []photos.Record{
			{UUID: "VID-1", OriginalFilename: "IMG_0001.MOV", Date: "2026-02-14T10:00:00+01:00", IsMovie: true, Latitude: &lat, Longitude: &lon},
			{UUID: "PHO-1", OriginalFilename: "IMG_0002.HEIC", Date: "2026-02-14T11:00:00+01:00", HasAdjustments: true},
			{UUID: "PHO-2", OriginalFilename: "IMG_0003.JPG", Date: "2026-02-15T09:00:00+01:00"},
			{UUID: "DUP-1", OriginalFilename: "IMG_0003 copy.JPG", Date: "2026-02-15T09:00:00+01:00"},
			{UUID: "MISSING", OriginalFilename: "IMG_0004.HEIC", Date: "not a date"},
		},
		exports: map[string][]string{
			"VID-1": {clip},
			"PHO-1": {photo, edited}, // original + edited rendition: edited wins
			"PHO-2": {other},
			"DUP-1": {other}, // same bytes as PHO-2
			// MISSING exports nothing, like an original stuck in iCloud
		},
	}

	enc := "libx264"
	if runtime.GOOS == "darwin" {
		enc = "h264_videotoolbox"
	}
	cfg := config.Config{Root: filepath.Join(t.TempDir(), "MapsAndSky"), Album: "Maps & Sky",
		FFmpegBin: ff, FFprobeBin: fp, SipsBin: "sips", VideoEncoder: enc, ExportBatch: 2}
	st := storetest.New()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	in := &ingest.Ingester{Cfg: cfg, Store: st, Library: lib, Log: log,
		Probe: func(ctx context.Context, p string) (*media.ProbeResult, error) { return media.Probe(ctx, fp, p) }}

	res, err := in.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if res.Found != 5 || res.New != 3 || res.Duplicates != 1 || res.Failed != 1 {
		t.Fatalf("first run = %+v", res)
	}
	if lib.calls != 3 { // 5 items in batches of 2
		t.Errorf("export calls = %d, want 3", lib.calls)
	}

	byUUID := map[string]*store.Asset{}
	for _, a := range st.Assets {
		byUUID[a.SourceID] = a
	}
	v := byUUID["VID-1"]
	if v.Kind != "video" || v.Width != 1920 || v.Height != 1080 || v.DurationS < 3.9 || v.Codec != "h264" {
		t.Errorf("video asset = %+v", v)
	}
	if v.Path != filepath.Join("originals", "2026", "02", "VID-1.mp4") {
		t.Errorf("video path = %s", v.Path)
	}
	if p := byUUID["PHO-1"]; !p.IsEdited {
		t.Error("edited rendition not chosen")
	}
	if d := byUUID["DUP-1"]; d.State != store.StateDuplicate || d.DuplicateOf == nil || *d.DuplicateOf != byUUID["PHO-2"].ID {
		t.Errorf("duplicate = %+v", d)
	}
	if _, ok := byUUID["MISSING"]; ok {
		t.Error("missing item should not be recorded, so it retries next run")
	}
	if len(st.Jobs) != 3 {
		t.Errorf("jobs = %d, want 3 (no job for the duplicate)", len(st.Jobs))
	}
	if left, _ := os.ReadDir(cfg.StagingDir()); len(left) != 0 {
		t.Errorf("staging not cleaned: %v", left)
	}

	// Proxies.
	b := &proxy.Builder{Cfg: cfg, Store: st, Log: log}
	w := &worker.Worker{Store: st, Log: log, Handlers: map[string]worker.Handler{
		store.JobProxy: func(ctx context.Context, j *store.Job) error { return b.Build(ctx, j.AssetID) },
	}}
	done, failed, err := w.Run(ctx, true)
	if err != nil || done != 3 || failed != 0 {
		for _, j := range st.Jobs {
			t.Log(j.LastError)
		}
		t.Fatalf("worker done=%d failed=%d err=%v", done, failed, err)
	}
	for _, a := range st.Assets {
		if a.State != store.StateProxyReady && a.State != store.StateDuplicate {
			t.Errorf("asset %s state %s", a.SourceID, a.State)
		}
	}
	vp := st.Proxies[[2]any{v.ID, proxy.KindVideo}]
	if vp == nil || vp.Width != 1280 || vp.Height != 720 || vp.FPS != 30 {
		t.Fatalf("video proxy = %+v", vp)
	}
	out, err := mediaRun(ctx, fp, "-v", "error", "-show_format", cfg.Abs(vp.Path))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(out), "location") || strings.Contains(out, "45.4479") {
		t.Errorf("proxy still carries location metadata:\n%s", out)
	}
	sheet := st.Proxies[[2]any{v.ID, proxy.KindContactSheet}]
	if sheet == nil || !exists(cfg.Abs(sheet.Path)) {
		t.Fatalf("contact sheet missing: %+v", sheet)
	}
	pp := st.Proxies[[2]any{byUUID["PHO-1"].ID, proxy.KindPhoto}]
	if pp == nil {
		t.Fatal("photo proxy missing")
	}
	img := decodeJPEG(t, cfg.Abs(pp.Path))
	if bnd := img.Bounds(); bnd.Dx() != 1600 || bnd.Dy() != 800 {
		t.Errorf("photo proxy = %v, want 1600x800", bnd)
	}
	if r, g, _, _ := img.At(800, 400).RGBA(); g < r { // edited (green) rendition was used
		t.Error("photo proxy built from original, not edited rendition")
	}

	// Second run: everything known, the missing item is retried and fails again.
	res2, err := in.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if res2.Skipped != 4 || res2.New != 0 || res2.Failed != 1 {
		t.Errorf("second run = %+v", res2)
	}
}

func TestLayout(t *testing.T) {
	cases := []struct {
		dur        float64
		interval   int
		tiles      int
		cols, rows int
	}{
		{4, 1, 4, 4, 1},
		{30, 1, 30, 6, 5},
		{60, 1, 60, 6, 10},
		{61, 2, 31, 6, 6},
		{600, 10, 60, 6, 10},
		{0, 1, 1, 1, 1},
	}
	for _, c := range cases {
		l := proxy.Layout(c.dur)
		if l.IntervalS != c.interval || l.Tiles != c.tiles || l.Cols != c.cols || l.Rows != c.rows {
			t.Errorf("Layout(%v) = %+v", c.dur, l)
		}
	}
}

func run(t *testing.T, name string, args ...string) {
	t.Helper()
	if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", name, err, out)
	}
}

func mediaRun(ctx context.Context, name string, args ...string) (string, error) {
	b, err := media.Run(ctx, name, args...)
	return string(b), err
}

func writeJPEG(t *testing.T, path string, w, h int, c color.Color) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatal(err)
	}
}

func decodeJPEG(t *testing.T, path string) image.Image {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := jpeg.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

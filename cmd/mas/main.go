// Command mas is the Maps & Sky pipeline.
//
//	mas doctor        check tools, permissions and the album
//	mas ingest        export new album items into the media root
//	mas work [-once]  process queued jobs (proxies for now)
//	mas run           ingest, then process the queue until empty
//	mas status        show counts, the last run and failed jobs
//	mas retry-failed  requeue failed jobs
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"mapsandsky/internal/config"
	"mapsandsky/internal/ingest"
	"mapsandsky/internal/media"
	"mapsandsky/internal/photos"
	"mapsandsky/internal/proxy"
	"mapsandsky/internal/store"
	"mapsandsky/internal/worker"
)

var version = "dev"

const usage = `usage: mas <command> [flags]

commands:
  doctor        check tools, permissions and the album
  ingest        export new items from the album into the media root
  work [-once]  process queued jobs
  run           ingest, then process the queue until it is empty
  status        show counts, the last ingest run and failed jobs
  retry-failed  put failed jobs back in the queue
  version       print the version

environment: MAS_ROOT (default ~/MapsAndSky), MAS_ALBUM (default "Maps & Sky"),
MAS_OSXPHOTOS, MAS_FFMPEG, MAS_FFPROBE, MAS_VIDEO_ENCODER, MAS_OSXPHOTOS_EXPORT_FLAGS
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		fatal(log, err)
	}
	cmd, args := os.Args[1], os.Args[2:]
	switch cmd {
	case "doctor":
		os.Exit(doctor(ctx, cfg))
	case "version":
		fmt.Println(version)
	case "ingest", "work", "run", "status", "retry-failed":
		if err := withStore(ctx, cfg, log, cmd, args); err != nil {
			fatal(log, err)
		}
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", cmd, usage)
		os.Exit(2)
	}
}

func withStore(ctx context.Context, cfg config.Config, log *slog.Logger, cmd string, args []string) error {
	if err := cfg.EnsureDirs(); err != nil {
		return err
	}
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		return fmt.Errorf("open %s: %w", cfg.DBPath(), err)
	}
	defer st.Close()

	if cmd == "status" {
		return status(ctx, st, cfg)
	}
	if cmd == "retry-failed" {
		n, err := st.RetryFailed(ctx)
		if err == nil {
			fmt.Printf("requeued %d failed job(s)\n", n)
		}
		return err
	}

	// Ingest and work change state: one process at a time, so a launchd run
	// and a manual run never overlap.
	unlock, err := lock(filepath.Join(cfg.Root, "mas.lock"))
	if err != nil {
		return err
	}
	defer unlock()

	switch cmd {
	case "ingest":
		return runIngest(ctx, cfg, st, log)
	case "work":
		fs := flag.NewFlagSet("work", flag.ExitOnError)
		once := fs.Bool("once", false, "exit when the queue is empty")
		fs.Parse(args)
		return runWork(ctx, cfg, st, log, *once)
	case "run":
		if err := runIngest(ctx, cfg, st, log); err != nil {
			return err
		}
		return runWork(ctx, cfg, st, log, true)
	}
	return nil
}

func runIngest(ctx context.Context, cfg config.Config, st store.Store, log *slog.Logger) error {
	in := &ingest.Ingester{
		Cfg:     cfg,
		Store:   st,
		Library: &photos.Osxphotos{Bin: cfg.OsxphotosBin, ExportFlags: cfg.ExportFlags},
		Probe: func(ctx context.Context, path string) (*media.ProbeResult, error) {
			return media.Probe(ctx, cfg.FFprobeBin, path)
		},
		Log: log,
	}
	res, err := in.Run(ctx)
	log.Info("ingest finished", "found", res.Found, "new", res.New, "already_known", res.Skipped,
		"duplicates", res.Duplicates, "failed", res.Failed)
	return err
}

func runWork(ctx context.Context, cfg config.Config, st store.Store, log *slog.Logger, once bool) error {
	b := &proxy.Builder{Cfg: cfg, Store: st, Log: log}
	w := &worker.Worker{
		Store: st,
		Log:   log,
		Handlers: map[string]worker.Handler{
			store.JobProxy: func(ctx context.Context, j *store.Job) error { return b.Build(ctx, j.AssetID) },
		},
	}
	done, failed, err := w.Run(ctx, once)
	log.Info("worker stopped", "done", done, "failed", failed)
	return err
}

func status(ctx context.Context, st *store.SQLite, cfg config.Config) error {
	s, err := st.Status(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("media root: %s\nalbum:      %s\n\n", cfg.Root, cfg.Album)
	fmt.Println("assets:", fmtCounts(s.AssetsByState))
	fmt.Println("jobs:  ", fmtCounts(s.JobsByState))
	if s.LastRun != nil {
		r := s.LastRun
		fmt.Printf("\nlast ingest (%s): found %d, new %d, duplicates %d, failed %d\n",
			s.LastRunAt, r.Found, r.New, r.Duplicates, r.Failed)
		if r.Error != "" {
			fmt.Println("  error:", r.Error)
		}
	}
	if len(s.FailedJobs) > 0 {
		fmt.Println("\nfailed jobs (run `mas retry-failed` after fixing the cause):")
		for _, j := range s.FailedJobs {
			fmt.Printf("  #%d %s asset %d: %s\n", j.ID, j.Kind, j.AssetID, firstLine(j.LastError))
		}
	}
	return nil
}

func doctor(ctx context.Context, cfg config.Config) int {
	bad := 0
	check := func(ok bool, name, detail string) {
		mark := "ok  "
		if !ok {
			mark = "FAIL"
			bad++
		}
		fmt.Printf("[%s] %-22s %s\n", mark, name, detail)
	}
	for _, bin := range []struct{ name, path, fix string }{
		{"osxphotos", cfg.OsxphotosBin, "uv tool install osxphotos"},
		{"ffmpeg", cfg.FFmpegBin, "brew install ffmpeg"},
		{"ffprobe", cfg.FFprobeBin, "brew install ffmpeg"},
		{"sips", cfg.SipsBin, "ships with macOS"},
	} {
		p, err := exec.LookPath(bin.path)
		if err != nil {
			check(false, bin.name, "not found; install with: "+bin.fix)
			continue
		}
		check(true, bin.name, p)
	}
	if out, err := media.Run(ctx, cfg.FFmpegBin, "-hide_banner", "-encoders"); err == nil {
		has := strings.Contains(string(out), cfg.VideoEncoder)
		check(has, "video encoder", cfg.VideoEncoder)
	}
	if out, err := media.Run(ctx, cfg.FFmpegBin, "-hide_banner", "-filters"); err == nil {
		has := strings.Contains(string(out), " zscale ")
		check(has, "zscale (HDR tonemap)", map[bool]string{true: "available", false: "missing: HDR proxies will look flat"}[has])
	}
	if err := cfg.EnsureDirs(); err != nil {
		check(false, "media root", err.Error())
	} else {
		var fs syscall.Statfs_t
		if err := syscall.Statfs(cfg.Root, &fs); err == nil {
			free := float64(fs.Bavail) * float64(fs.Bsize) / (1 << 30)
			check(free > 20, "media root", fmt.Sprintf("%s (%.0f GB free)", cfg.Root, free))
		}
	}
	qctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	fmt.Printf("\nquerying album %q (the first run may trigger a Photos permission prompt)…\n", cfg.Album)
	recs, err := (&photos.Osxphotos{Bin: cfg.OsxphotosBin}).Query(qctx, cfg.Album)
	switch {
	case err != nil:
		check(false, "album query", firstLine(err.Error()))
	case len(recs) == 0:
		check(false, "album query", "no items: create the album in Photos and add a few items")
	default:
		videos := 0
		for _, r := range recs {
			if r.IsMovie {
				videos++
			}
		}
		check(true, "album query", fmt.Sprintf("%d items (%d videos, %d photos)", len(recs), videos, len(recs)-videos))
	}
	if bad > 0 {
		fmt.Printf("\n%d check(s) failed\n", bad)
		return 1
	}
	fmt.Println("\nall checks passed; next: mas run")
	return 0
}

func lock(path string) (func(), error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, errors.New("another mas ingest/work/run is already running")
		}
		return nil, err
	}
	return func() {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, nil
}

func fmtCounts(m map[string]int) string {
	if len(m) == 0 {
		return "none"
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%s=%d", k, m[k])
	}
	return strings.Join(parts, "  ")
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	return s
}

func fatal(log *slog.Logger, err error) {
	log.Error(err.Error())
	os.Exit(1)
}

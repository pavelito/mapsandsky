# Maps & Sky pipeline

Local media pipeline for @mapsandsky, running on the Mac mini. Milestone 1 turns
the `Maps & Sky` album in iCloud Photos into a catalogued library of originals
and analysis-ready proxies.

```
iCloud Photos album ──osxphotos──▶ originals/ ──ffmpeg──▶ proxies/  (+ mas.db)
```

## Setup (once)

```bash
brew install go uv                 # Go 1.26+ (modernc.org/sqlite requires it)
brew tap homebrew-ffmpeg/ffmpeg    # core ffmpeg lacks zscale, needed for HDR proxies
brew install homebrew-ffmpeg/ffmpeg/ffmpeg --with-zimg
uv tool install osxphotos          # installs to ~/.local/bin
cd ~/code/mapsandsky
go mod tidy                        # fetches the SQLite driver (modernc.org/sqlite, pure Go)
go test ./...                      # unit + end-to-end tests with generated media
go build -o bin/mas ./cmd/mas      # → bin/mas
```

Photos on this Mac must be signed in to your iCloud account. Keep
**Optimize Mac Storage** on: `mas` downloads originals only for album items.

## First run

```bash
bin/mas doctor    # checks tools, encoder, disk space and reads the album
bin/mas run       # ingest new album items, then build proxies
bin/mas status
```

The first album read triggers a macOS prompt to let Terminal access Photos.
Allow it. If you deny it, re-enable it in System Settings → Privacy & Security → Photos.

## Commands

| Command | What it does |
| --- | --- |
| `mas doctor` | Checks osxphotos, FFmpeg, sips, the VideoToolbox encoder, HDR tonemapping, disk space, and the album |
| `mas ingest` | Exports new album items (downloading iCloud originals), hashes, dedupes, probes, queues proxy jobs |
| `mas work [-once]` | Processes queued jobs; without `-once` it keeps polling |
| `mas run` | `ingest`, then `work -once` |
| `mas status` | Asset and job counts, last ingest, failed jobs |
| `mas retry-failed` | Requeues failed jobs after you fix the cause |

Every command is safe to re-run. Items already ingested are skipped; items that
fail (for example an original that would not download) are retried next run.
A lock file stops a second `ingest`/`work`/`run` from overlapping.

## Media root (`~/MapsAndSky`, override with `MAS_ROOT`)

```
mas.db                         SQLite: assets, proxies, jobs, ingest runs
originals/2026/02/<uuid>.heic  exported originals (edited rendition when one exists)
proxies/<asset id>/
    video_720.mp4              short side 720, 30 fps CFR, SDR, no metadata
    contact_sheet.jpg          1 tile every N s (≤60 tiles), tile i = i×N seconds
    photo_1600.jpg             long side 1600, upright, no metadata
staging/                       scratch for osxphotos exports, emptied after each run
```

To move media to an external SSD later: `MAS_ROOT=/Volumes/<ssd>/MapsAndSky`.

## Guarantees

- **The Photos library is never modified.** `osxphotos query` is read-only and
  `export` copies files out; nothing in this repo deletes or edits Photos items.
- **Proxies carry no metadata.** GPS, device and timestamp tags are stripped
  (`-map_metadata -1`), because proxies are what gets sent to cloud AI. GPS is
  kept in `mas.db` for trip grouping and never written into outputs.
- **Timestamps map back to originals.** Proxies are constant 30 fps from the
  original's first frame: `original_time = proxy_time + time_offset_s`.
- **Duplicates are linked, not copied.** Same bytes under a second Photos item
  get a `DUPLICATE` row pointing at the first asset and no work queued.

## To verify on the first real run

1. osxphotos reads the library on macOS 27 (`mas doctor` checks this).
2. Portrait HEIC photos come out upright in `proxies/*/photo_1600.jpg`. sips
   decodes HEIC and FFmpeg applies the orientation tag; check a few.
3. iPhone HDR clips look natural in `video_720.mp4`. This needs FFmpeg's zscale,
   which Homebrew's core FFmpeg no longer includes: use the tap build from Setup.
4. Large iCloud downloads finish within the 30-minute per-batch timeout.

## Configuration

| Variable | Default |
| --- | --- |
| `MAS_ROOT` | `~/MapsAndSky` |
| `MAS_ALBUM` | `Maps & Sky` |
| `MAS_OSXPHOTOS`, `MAS_FFMPEG`, `MAS_FFPROBE`, `MAS_SIPS` | found on `PATH` |
| `MAS_VIDEO_ENCODER` | `h264_videotoolbox` |
| `MAS_OSXPHOTOS_EXPORT_FLAGS` | `--download-missing --use-photokit --skip-original-if-edited --skip-live --filename {uuid}` |

## Layout

```
cmd/mas/             CLI
internal/config/     MAS_* settings and media paths
internal/store/      SQLite schema and queries; storetest/ has an in-memory fake
internal/photos/     osxphotos wrapper (query, export)
internal/ingest/     album → originals, dedupe, probe, enqueue
internal/media/      ffprobe and command helpers
internal/proxy/      video, contact-sheet and photo proxies
internal/worker/     job queue runner with retries and backoff
```

Next milestone: `score` → `analyze` (Gemini) → `plan` → `render` for the first Reel.
# mapsandsky
# mapsandsky

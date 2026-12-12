# Maps & Sky pipeline

Local AI social media manager for the @mapsandsky Instagram brand, running on a Mac mini (M2, 16 GB, macOS 27).

- `docs/plan.md`: what we're building, the build order and the open decisions.
- `docs/creative-direction.md`: look, edit rhythm, captions and comment voice.

Both are exported from a claude.ai doc, which stays the source of truth. Don't edit them here; ask Pavel to re-export when they change.

## Where things stand

Milestone 1 (ingest and proxies) is written but has not yet run on real data. Milestone 2 is the first Reel: score → analyze (Gemini) → plan → render.

## Commands

```bash
go mod tidy                      # fetches modernc.org/sqlite (pure Go, no cgo)
go test ./...
go build -o bin/mas ./cmd/mas
bin/mas doctor | run | status | retry-failed
```

Media root: `~/MapsAndSky` (`MAS_ROOT`). See README.md for the layout and the environment variables.

## Rules that must hold

- Never modify, delete or write to the Photos library. osxphotos may only `query` and `export` into our staging directory.
- Anything sent to a cloud API (proxies, frames) carries no metadata: no GPS, no device tags (`-map_metadata -1`).
- Proxies are 30 fps CFR from the original's first frame, so `original_time = proxy_time + time_offset_s`. Keep this true, because AI timestamps depend on it.
- Every step stays idempotent and safe to re-run. Failures are recorded and retried, never silently dropped.
- AI emits structured JSON that Go validates. It never builds shell commands.
- Nothing follows, likes or comments on other Instagram accounts automatically. The growth engine only drafts comments for Pavel to post by hand.
- Keep it simple: Go plus SQLite, no Temporal, Docker or microservices.

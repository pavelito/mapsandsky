# Maps & Sky — what we're building

> Exported from https://claude.ai/artifact/U6nTjH4Tg6kr4KsmnhMCk6 on 2026-12-12. The doc is the source of truth; re-export when it changes.

Dec 12, 2026 · @Pavel Pratyush

## Summary

A local AI social media manager for @mapsandsky, running on the Mac mini, made of two engines that share one database. The **media pipeline** turns photos and videos you drop into the `Maps & Sky` iCloud album into a reviewable 9:16 Reel with caption and cover. The **growth engine** finds creators in your niches, drafts specific comments on their latest posts, and hands you a short daily queue to act on from your phone.

You stay in the loop for three actions: approving each post, posting it, and tapping post/follow on growth suggestions. Everything else is automated. The system never follows, comments or likes on other accounts by itself, because Instagram offers no API for that and bot-driven engagement gets new accounts restricted.

## How it fits together

_(Diagram in the doc: system overview · two engines, one database, one review page)_

Only selected proxies leave the Mac for Gemini; originals, renders and the database stay local. Both engines feed one review page, and every public action goes through you.

## Media pipeline

One Go binary, `mas`, runs each step as a subcommand and as a job in a SQLite queue. Each step is idempotent, so a crash or an iCloud stall resumes where it stopped.

| Step | What it does | Runs where | AI? |
| --- | --- | --- | --- |
| `ingest` | Exports new items from the `Maps & Sky` album via osxphotos (downloading iCloud originals), records Photos asset ID + content hash, never touches the source library | Mac | No |
| `proxy` | 720p proxies and a 1 fps contact sheet per clip, with a timestamp map back to the original (VFR, rotation, HDR) | Mac | No |
| `score` | Scene cuts, blur, exposure, motion (FFmpeg / PySceneDetect) plus Apple Vision aesthetics score for photos; drops weak material before any cloud call | Mac | Local only |
| `analyze` | Sends surviving clips to Gemini; gets back JSON segments with subject, motion, quality notes and timestamps | Cloud | Yes |
| `plan` | Model writes an edit plan in our JSON schema; Go validates clip bounds, duration and asset IDs and rejects bad plans | Cloud + Mac | Yes |
| `render` | Compiles the plan to an FFmpeg filtergraph; renders 1080×1920 from originals with VideoToolbox encoding; strips GPS from outputs | Mac | No |
| `review` | Phone-friendly page over Tailscale: watch, approve, reject or request a revision with a note; exports the ready-to-post package | Mac | No |

The ready-to-post package is the video, a JPEG cover, caption and hashtags. The only source is iCloud Photos. 360 clips are reframed by hand in the Insta360 app; once an export is in the album, the pipeline treats it as an ordinary video.

## Growth engine

The growth engine does the research and writing; you do the tap. Target: 10–15 cards a day, about 10 minutes.

1. **Discover.** A nightly job uses Instagram's official Business Discovery and Hashtag Search APIs to find professional accounts in your niches: Alpine and Pyrenean snowboarding, GA pilots and airfields, hiking, mountain travel. Hashtag Search allows 30 unique hashtags per rolling 7 days, so hashtags are rotated as a budget.
2. **Rank.** Each account is scored on niche fit (AI looks at their recent posts), engagement rate, posting recency and audience size relative to yours. Accounts you've already engaged with cool down for a set period.
3. **Draft.** For each pick, the AI looks at their latest post and writes one specific comment in the Maps & Sky voice: a real question or observation about the line, the route, the airfield. Generic praise is rejected by a filter.
4. **Queue.** The review page shows each card with the post preview, the drafted comment (one tap to copy), a follow suggestion, and a link that opens the post in the Instagram app. You edit if needed, paste, post and follow yourself, then mark the card done or skipped.
5. **Learn.** The system tracks follow-backs, replies to your comments and profile visits, and shifts future ranking and comment style toward what works.
6. **Your own account.** Comments and @mentions on your posts arrive by webhook; the AI drafts replies for one-tap approval and the API posts them. Collaboration candidates (creators worth a joint post) are flagged separately.

## What stays manual

| Action | Why it stays with you |
| --- | --- |
| Approving every post | Editorial control and a privacy check (faces, registrations, home locations) before anything goes public |
| Posting to Instagram, YouTube, TikTok | Your choice for v1; API publishing can be added later without changing the pipeline |
| Commenting on and following other accounts | No official API exists for either; Hashtag Search explicitly forbids commenting on media it returns, and bot-driven engagement triggers action blocks on new accounts |
| Editing 360 footage | You reframe in the Insta360 app, where tracking and stabilization are best; add the export to the album and it flows through like any clip |

## Stack and runtime on the Mac mini

Everything runs natively on macOS under your user account; no Docker, Kubernetes or Temporal for v1.

| Layer | Choice | Note |
| --- | --- | --- |
| Orchestrator | Go, single binary `mas` | Subcommands for manual runs, a worker loop for the queue |
| State | SQLite (WAL mode) | Assets, jobs, plans, renders, approvals, growth targets, outcomes; move to Postgres only if needed |
| iCloud ingest | osxphotos CLI | Swift PhotoKit helper later if osxphotos proves flaky |
| Media | FFmpeg / ffprobe, VideoToolbox | PySceneDetect for scene cuts; Apple Vision via a small Swift CLI for aesthetics |
| Video AI | Gemini API via Go SDK | Behind a provider interface so Claude or OpenAI can be benchmarked on planning and captions |
| Instagram | Graph API with Facebook Login for Business | Needed for Hashtag Search, Collaborators and resumable local uploads; requires a Facebook Page and App Review |
| Review UI | Go `net/http` + server-rendered HTML | Reached from your iPhone over Tailscale; no public port |
| Process management | launchd LaunchAgent | Auto-login, sleep disabled, restarts on crash |
| Storage | `~/MapsAndSky/` on internal or external SSD | `originals/`, `proxies/`, `renders/`, `exports/` |
| Secrets | macOS Keychain | Brand API tokens kept apart from your personal iCloud credentials |

## Build order

Each milestone ends with something you can use, and the Tignes trip is the test set throughout.

1. **Foundations.** Repo, SQLite schema, job queue, `mas ingest` and `mas proxy` against the real album. Done when a re-run imports nothing new and every asset traces back to its Photos ID.
2. **First Reel.** `score`, `analyze`, `plan`, `render` on iPhone footage only. Done when one command produces a watchable 30-second vertical edit from Tignes.
3. **Review on your phone.** Tailscale review page with approve, reject, revise; export of the ready-to-post package. Done when you post your first Reel from it.
4. **Instagram access (runs in parallel from milestone 1).** Creator/Business account, Facebook Page, Meta app, App Review for Public Content Access. This has external wait time, so it starts early.
5. **Growth queue.** Discovery, ranking, comment drafting and the daily card queue. Done when a morning's queue takes under 10 minutes.
6. **Learning and own-account replies.** Outcome tracking, webhooks for comments and mentions, drafted replies.
7. **Maps.** Route and flight-track overlays where source data exists and you approve disclosure.

## Open decisions

- [ ] Mac mini chip, RAM, macOS version and storage (internal free space, external SSD)
- [ ] Folder on the Mac for the repo and media root
- [ ] Instagram account type today (Personal, Creator or Business)
- [ ] Facebook Page for the brand, and which Facebook account administers it
- [ ] Daily growth queue size and which niches to seed discovery with
- [ ] Privacy rules for outputs: faces of others, aircraft registrations, home airfield, GPS traces

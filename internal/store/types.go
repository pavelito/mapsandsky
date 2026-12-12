// Package store persists assets, proxies and jobs.
package store

import (
	"context"
	"errors"
	"time"
)

// Asset states, in lifecycle order. Later milestones add ANALYZED, PLANNED…
const (
	StateIngested   = "INGESTED"
	StateProxyReady = "PROXY_READY"
	StateDuplicate  = "DUPLICATE"
	StateFailed     = "FAILED"
)

// Job states.
const (
	JobQueued  = "queued"
	JobRunning = "running"
	JobDone    = "done"
	JobFailed  = "failed"
)

// Job kinds.
const (
	JobProxy = "proxy"
)

// ErrNotFound is returned when a lookup matches nothing.
var ErrNotFound = errors.New("not found")

// Asset is one exported original. Paths are relative to the media root.
type Asset struct {
	ID               int64
	Source           string // "photos"
	SourceID         string // Photos UUID
	SHA256           string
	Kind             string // "photo" | "video"
	Path             string
	OriginalFilename string
	IsEdited         bool
	CapturedAt       string // RFC 3339 with offset, as Photos reports it
	Latitude         *float64
	Longitude        *float64
	Width, Height    int // display dimensions (rotation applied)
	DurationS        float64
	FPS              float64
	Rotation         int
	Codec            string
	ColorTransfer    string
	StartTimeS       float64 // container start time; proxy t=0 maps here
	Bytes            int64
	State            string
	DuplicateOf      *int64
	MetadataJSON     string
}

// Proxy is a derived low-resolution file used for analysis and review.
type Proxy struct {
	ID          int64
	AssetID     int64
	Kind        string // "video_720" | "contact_sheet" | "photo_1600"
	Path        string
	Width       int
	Height      int
	FPS         float64
	TimeOffsetS float64 // original_time = proxy_time + TimeOffsetS
	ParamsJSON  string
}

// Job is a unit of queued work.
type Job struct {
	ID          int64
	Kind        string
	AssetID     int64
	State       string
	Attempts    int
	MaxAttempts int
	LastError   string
}

// IngestRun records one pass over the album.
type IngestRun struct {
	ID         int64
	Album      string
	Found      int
	New        int
	Duplicates int
	Failed     int
	Error      string
}

// Store is what the pipeline needs from persistence. *SQLite implements it;
// tests use an in-memory fake.
type Store interface {
	KnownSourceIDs(ctx context.Context, source string) (map[string]bool, error)
	AssetBySHA(ctx context.Context, sha string) (*Asset, error)
	GetAsset(ctx context.Context, id int64) (*Asset, error)
	InsertAsset(ctx context.Context, a *Asset) (int64, error)
	SetAssetState(ctx context.Context, id int64, state string) error
	UpsertProxy(ctx context.Context, p *Proxy) error

	EnqueueJob(ctx context.Context, kind string, assetID int64) error
	ClaimJob(ctx context.Context, kinds ...string) (*Job, error) // ErrNotFound when idle
	CompleteJob(ctx context.Context, id int64) error
	FailJob(ctx context.Context, id int64, cause error, retryAfter time.Duration) error
	ResetStaleJobs(ctx context.Context) (int, error)

	StartIngestRun(ctx context.Context, album string) (int64, error)
	FinishIngestRun(ctx context.Context, r IngestRun) error
}

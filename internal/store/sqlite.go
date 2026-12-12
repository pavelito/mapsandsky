package store

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"time"
)

//go:embed schema.sql
var schemaSQL string

const schemaVersion = 1

// timeFmt is fixed-width so stored timestamps sort lexicographically.
const timeFmt = "2006-01-02T15:04:05.000000Z"

func now() string { return time.Now().UTC().Format(timeFmt) }

// SQLite implements Store on a single SQLite file.
type SQLite struct {
	db *sql.DB
}

var _ Store = (*SQLite)(nil)

// Open opens (creating if needed) and migrates the database at path.
func Open(path string) (*SQLite, error) {
	dsn := "file:" + path +
		"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, err
	}
	// One writer keeps SQLite simple; the workload is tiny.
	db.SetMaxOpenConns(1)
	s := &SQLite{db: db}
	if err := s.migrate(context.Background()); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

func (s *SQLite) Close() error { return s.db.Close() }

func (s *SQLite) migrate(ctx context.Context) error {
	var v int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v); err != nil {
		return err
	}
	if v >= schemaVersion {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, schemaSQL); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", schemaVersion)); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLite) KnownSourceIDs(ctx context.Context, source string) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT source_id FROM assets WHERE source = ?", source)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

const assetCols = `id, source, source_id, sha256, kind, path, coalesce(original_filename,''),
	is_edited, coalesce(captured_at,''), latitude, longitude, coalesce(width,0), coalesce(height,0),
	coalesce(duration_s,0), coalesce(fps,0), coalesce(rotation,0), coalesce(codec,''),
	coalesce(color_transfer,''), start_time_s, bytes, state, duplicate_of, coalesce(metadata_json,'')`

func scanAsset(row interface{ Scan(...any) error }) (*Asset, error) {
	var a Asset
	var edited int
	var lat, lon sql.NullFloat64
	var dup sql.NullInt64
	err := row.Scan(&a.ID, &a.Source, &a.SourceID, &a.SHA256, &a.Kind, &a.Path, &a.OriginalFilename,
		&edited, &a.CapturedAt, &lat, &lon, &a.Width, &a.Height,
		&a.DurationS, &a.FPS, &a.Rotation, &a.Codec,
		&a.ColorTransfer, &a.StartTimeS, &a.Bytes, &a.State, &dup, &a.MetadataJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a.IsEdited = edited != 0
	if lat.Valid {
		a.Latitude = &lat.Float64
	}
	if lon.Valid {
		a.Longitude = &lon.Float64
	}
	if dup.Valid {
		a.DuplicateOf = &dup.Int64
	}
	return &a, nil
}

func (s *SQLite) AssetBySHA(ctx context.Context, sha string) (*Asset, error) {
	return scanAsset(s.db.QueryRowContext(ctx,
		"SELECT "+assetCols+" FROM assets WHERE sha256 = ? AND state != ? ORDER BY id LIMIT 1", sha, StateDuplicate))
}

func (s *SQLite) GetAsset(ctx context.Context, id int64) (*Asset, error) {
	return scanAsset(s.db.QueryRowContext(ctx, "SELECT "+assetCols+" FROM assets WHERE id = ?", id))
}

func (s *SQLite) InsertAsset(ctx context.Context, a *Asset) (int64, error) {
	ts := now()
	res, err := s.db.ExecContext(ctx, `INSERT INTO assets (
		source, source_id, sha256, kind, path, original_filename, is_edited, captured_at,
		latitude, longitude, width, height, duration_s, fps, rotation, codec, color_transfer,
		start_time_s, bytes, state, duplicate_of, metadata_json, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.Source, a.SourceID, a.SHA256, a.Kind, a.Path, a.OriginalFilename, boolInt(a.IsEdited), a.CapturedAt,
		a.Latitude, a.Longitude, a.Width, a.Height, a.DurationS, a.FPS, a.Rotation, a.Codec, a.ColorTransfer,
		a.StartTimeS, a.Bytes, a.State, a.DuplicateOf, a.MetadataJSON, ts, ts)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	a.ID = id
	return id, err
}

func (s *SQLite) SetAssetState(ctx context.Context, id int64, state string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE assets SET state = ?, updated_at = ? WHERE id = ?", state, now(), id)
	return err
}

func (s *SQLite) UpsertProxy(ctx context.Context, p *Proxy) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO proxies
		(asset_id, kind, path, width, height, fps, time_offset_s, params_json, created_at)
		VALUES (?,?,?,?,?,?,?,?,?)
		ON CONFLICT (asset_id, kind) DO UPDATE SET path = excluded.path, width = excluded.width,
			height = excluded.height, fps = excluded.fps, time_offset_s = excluded.time_offset_s,
			params_json = excluded.params_json, created_at = excluded.created_at`,
		p.AssetID, p.Kind, p.Path, p.Width, p.Height, p.FPS, p.TimeOffsetS, p.ParamsJSON, now())
	return err
}

// EnqueueJob is a no-op when the same job is already queued or running.
func (s *SQLite) EnqueueJob(ctx context.Context, kind string, assetID int64) error {
	ts := now()
	_, err := s.db.ExecContext(ctx, `INSERT INTO jobs (kind, asset_id, state, run_after, created_at, updated_at)
		VALUES (?,?,?,?,?,?) ON CONFLICT DO NOTHING`, kind, assetID, JobQueued, ts, ts, ts)
	return err
}

// ClaimJob atomically moves the oldest runnable job to running.
func (s *SQLite) ClaimJob(ctx context.Context, kinds ...string) (*Job, error) {
	if len(kinds) == 0 {
		return nil, errors.New("ClaimJob: no kinds")
	}
	ph := strings.TrimSuffix(strings.Repeat("?,", len(kinds)), ",")
	ts := now()
	args := []any{JobRunning, ts, JobQueued, ts}
	for _, k := range kinds {
		args = append(args, k)
	}
	var j Job
	err := s.db.QueryRowContext(ctx, `UPDATE jobs SET state = ?, attempts = attempts + 1, updated_at = ?
		WHERE id = (SELECT id FROM jobs WHERE state = ? AND run_after <= ? AND kind IN (`+ph+`)
		            ORDER BY run_after, id LIMIT 1)
		RETURNING id, kind, coalesce(asset_id, 0), state, attempts, max_attempts, coalesce(last_error, '')`,
		args...).Scan(&j.ID, &j.Kind, &j.AssetID, &j.State, &j.Attempts, &j.MaxAttempts, &j.LastError)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (s *SQLite) CompleteJob(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, "UPDATE jobs SET state = ?, last_error = NULL, updated_at = ? WHERE id = ?",
		JobDone, now(), id)
	return err
}

// FailJob requeues with a delay, or marks the job failed once attempts are used up.
func (s *SQLite) FailJob(ctx context.Context, id int64, cause error, retryAfter time.Duration) error {
	msg := cause.Error()
	if len(msg) > 4000 {
		msg = msg[len(msg)-4000:]
	}
	ts := now()
	_, err := s.db.ExecContext(ctx, `UPDATE jobs SET
		state = CASE WHEN attempts >= max_attempts THEN ? ELSE ? END,
		run_after = ?, last_error = ?, updated_at = ? WHERE id = ?`,
		JobFailed, JobQueued, time.Now().UTC().Add(retryAfter).Format(timeFmt), msg, ts, id)
	return err
}

// ResetStaleJobs requeues jobs left running by a crashed worker.
func (s *SQLite) ResetStaleJobs(ctx context.Context) (int, error) {
	res, err := s.db.ExecContext(ctx, "UPDATE jobs SET state = ?, updated_at = ? WHERE state = ?",
		JobQueued, now(), JobRunning)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

func (s *SQLite) StartIngestRun(ctx context.Context, album string) (int64, error) {
	res, err := s.db.ExecContext(ctx, "INSERT INTO ingest_runs (album, started_at) VALUES (?, ?)", album, now())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *SQLite) FinishIngestRun(ctx context.Context, r IngestRun) error {
	_, err := s.db.ExecContext(ctx, `UPDATE ingest_runs SET finished_at = ?, found = ?, new = ?,
		duplicates = ?, failed = ?, error = nullif(?, '') WHERE id = ?`,
		now(), r.Found, r.New, r.Duplicates, r.Failed, r.Error, r.ID)
	return err
}

// Status summarises counts for `mas status`.
type Status struct {
	AssetsByState map[string]int
	JobsByState   map[string]int
	LastRun       *IngestRun
	LastRunAt     string
	FailedJobs    []Job
}

func (s *SQLite) Status(ctx context.Context) (*Status, error) {
	st := &Status{AssetsByState: map[string]int{}, JobsByState: map[string]int{}}
	if err := countInto(ctx, s.db, "SELECT state, count(*) FROM assets GROUP BY state", st.AssetsByState); err != nil {
		return nil, err
	}
	if err := countInto(ctx, s.db, "SELECT state, count(*) FROM jobs GROUP BY state", st.JobsByState); err != nil {
		return nil, err
	}
	var r IngestRun
	var at string
	err := s.db.QueryRowContext(ctx, `SELECT id, album, found, new, duplicates, failed, coalesce(error,''),
		coalesce(finished_at, started_at) FROM ingest_runs ORDER BY id DESC LIMIT 1`).
		Scan(&r.ID, &r.Album, &r.Found, &r.New, &r.Duplicates, &r.Failed, &r.Error, &at)
	if err == nil {
		st.LastRun, st.LastRunAt = &r, at
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, kind, coalesce(asset_id,0), state, attempts, max_attempts,
		coalesce(last_error,'') FROM jobs WHERE state = ? ORDER BY id DESC LIMIT 10`, JobFailed)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var j Job
		if err := rows.Scan(&j.ID, &j.Kind, &j.AssetID, &j.State, &j.Attempts, &j.MaxAttempts, &j.LastError); err != nil {
			return nil, err
		}
		st.FailedJobs = append(st.FailedJobs, j)
	}
	return st, rows.Err()
}

// RetryFailed puts failed jobs back in the queue with fresh attempts.
func (s *SQLite) RetryFailed(ctx context.Context) (int, error) {
	ts := now()
	res, err := s.db.ExecContext(ctx, `UPDATE jobs SET state = ?, attempts = 0, run_after = ?, updated_at = ?
		WHERE state = ?`, JobQueued, ts, ts, JobFailed)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

func countInto(ctx context.Context, db *sql.DB, q string, m map[string]int) error {
	rows, err := db.QueryContext(ctx, q)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var n int
		if err := rows.Scan(&k, &n); err != nil {
			return err
		}
		m[k] = n
	}
	return rows.Err()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

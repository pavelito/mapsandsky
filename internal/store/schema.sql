-- Schema v1. Paths are relative to the media root.
CREATE TABLE IF NOT EXISTS assets (
    id                INTEGER PRIMARY KEY,
    source            TEXT    NOT NULL,
    source_id         TEXT    NOT NULL,
    sha256            TEXT    NOT NULL,
    kind              TEXT    NOT NULL CHECK (kind IN ('photo', 'video')),
    path              TEXT    NOT NULL,
    original_filename TEXT,
    is_edited         INTEGER NOT NULL DEFAULT 0,
    captured_at       TEXT,
    latitude          REAL,
    longitude         REAL,
    width             INTEGER,
    height            INTEGER,
    duration_s        REAL,
    fps               REAL,
    rotation          INTEGER,
    codec             TEXT,
    color_transfer    TEXT,
    start_time_s      REAL    NOT NULL DEFAULT 0,
    bytes             INTEGER NOT NULL,
    state             TEXT    NOT NULL,
    duplicate_of      INTEGER REFERENCES assets (id),
    metadata_json     TEXT,
    created_at        TEXT    NOT NULL,
    updated_at        TEXT    NOT NULL,
    UNIQUE (source, source_id)
);
CREATE INDEX IF NOT EXISTS assets_sha256 ON assets (sha256);
CREATE INDEX IF NOT EXISTS assets_state ON assets (state);

CREATE TABLE IF NOT EXISTS proxies (
    id            INTEGER PRIMARY KEY,
    asset_id      INTEGER NOT NULL REFERENCES assets (id),
    kind          TEXT    NOT NULL,
    path          TEXT    NOT NULL,
    width         INTEGER,
    height        INTEGER,
    fps           REAL,
    time_offset_s REAL    NOT NULL DEFAULT 0,
    params_json   TEXT,
    created_at    TEXT    NOT NULL,
    UNIQUE (asset_id, kind)
);

CREATE TABLE IF NOT EXISTS jobs (
    id           INTEGER PRIMARY KEY,
    kind         TEXT    NOT NULL,
    asset_id     INTEGER REFERENCES assets (id),
    state        TEXT    NOT NULL,
    attempts     INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL DEFAULT 3,
    last_error   TEXT,
    run_after    TEXT    NOT NULL,
    created_at   TEXT    NOT NULL,
    updated_at   TEXT    NOT NULL
);
-- At most one live job per (kind, asset).
CREATE UNIQUE INDEX IF NOT EXISTS jobs_live ON jobs (kind, asset_id)
    WHERE state IN ('queued', 'running');
CREATE INDEX IF NOT EXISTS jobs_claim ON jobs (state, run_after);

CREATE TABLE IF NOT EXISTS ingest_runs (
    id          INTEGER PRIMARY KEY,
    album       TEXT    NOT NULL,
    started_at  TEXT    NOT NULL,
    finished_at TEXT,
    found       INTEGER NOT NULL DEFAULT 0,
    new         INTEGER NOT NULL DEFAULT 0,
    duplicates  INTEGER NOT NULL DEFAULT 0,
    failed      INTEGER NOT NULL DEFAULT 0,
    error       TEXT
);

// Package storetest provides an in-memory store.Store for tests.
package storetest

import (
	"context"
	"sync"
	"time"

	"mapsandsky/internal/store"
)

// Mem is a minimal, mutex-guarded implementation of store.Store.
type Mem struct {
	mu      sync.Mutex
	Assets  []*store.Asset
	Proxies map[[2]any]*store.Proxy
	Jobs    []*store.Job
	Runs    []store.IngestRun
}

var _ store.Store = (*Mem)(nil)

func New() *Mem { return &Mem{Proxies: map[[2]any]*store.Proxy{}} }

func (m *Mem) KnownSourceIDs(_ context.Context, source string) (map[string]bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[string]bool{}
	for _, a := range m.Assets {
		if a.Source == source {
			out[a.SourceID] = true
		}
	}
	return out, nil
}

func (m *Mem) AssetBySHA(_ context.Context, sha string) (*store.Asset, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range m.Assets {
		if a.SHA256 == sha && a.State != store.StateDuplicate {
			c := *a
			return &c, nil
		}
	}
	return nil, store.ErrNotFound
}

func (m *Mem) GetAsset(_ context.Context, id int64) (*store.Asset, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range m.Assets {
		if a.ID == id {
			c := *a
			return &c, nil
		}
	}
	return nil, store.ErrNotFound
}

func (m *Mem) InsertAsset(_ context.Context, a *store.Asset) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := *a
	c.ID = int64(len(m.Assets) + 1)
	a.ID = c.ID
	m.Assets = append(m.Assets, &c)
	return c.ID, nil
}

func (m *Mem) SetAssetState(_ context.Context, id int64, state string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range m.Assets {
		if a.ID == id {
			a.State = state
			return nil
		}
	}
	return store.ErrNotFound
}

func (m *Mem) UpsertProxy(_ context.Context, p *store.Proxy) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := *p
	m.Proxies[[2]any{p.AssetID, p.Kind}] = &c
	return nil
}

func (m *Mem) EnqueueJob(_ context.Context, kind string, assetID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, j := range m.Jobs {
		if j.Kind == kind && j.AssetID == assetID && (j.State == store.JobQueued || j.State == store.JobRunning) {
			return nil
		}
	}
	m.Jobs = append(m.Jobs, &store.Job{ID: int64(len(m.Jobs) + 1), Kind: kind, AssetID: assetID,
		State: store.JobQueued, MaxAttempts: 3})
	return nil
}

func (m *Mem) ClaimJob(_ context.Context, kinds ...string) (*store.Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, j := range m.Jobs {
		if j.State != store.JobQueued {
			continue
		}
		for _, k := range kinds {
			if j.Kind == k {
				j.State = store.JobRunning
				j.Attempts++
				c := *j
				return &c, nil
			}
		}
	}
	return nil, store.ErrNotFound
}

func (m *Mem) CompleteJob(_ context.Context, id int64) error {
	return m.setJob(id, func(j *store.Job) { j.State = store.JobDone })
}

func (m *Mem) FailJob(_ context.Context, id int64, cause error, _ time.Duration) error {
	return m.setJob(id, func(j *store.Job) {
		j.LastError = cause.Error()
		if j.Attempts >= j.MaxAttempts {
			j.State = store.JobFailed
		} else {
			j.State = store.JobQueued
		}
	})
}

func (m *Mem) ResetStaleJobs(context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, j := range m.Jobs {
		if j.State == store.JobRunning {
			j.State = store.JobQueued
			n++
		}
	}
	return n, nil
}

func (m *Mem) StartIngestRun(_ context.Context, album string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Runs = append(m.Runs, store.IngestRun{ID: int64(len(m.Runs) + 1), Album: album})
	return int64(len(m.Runs)), nil
}

func (m *Mem) FinishIngestRun(_ context.Context, r store.IngestRun) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Runs[r.ID-1] = r
	return nil
}

func (m *Mem) setJob(id int64, f func(*store.Job)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, j := range m.Jobs {
		if j.ID == id {
			f(j)
			return nil
		}
	}
	return store.ErrNotFound
}

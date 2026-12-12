//go:build !nodriver

package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestSQLiteLifecycle(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "mas.db")
	s, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	lat := 45.45
	a := &Asset{Source: "photos", SourceID: "U1", SHA256: "abc", Kind: "video", Path: "originals/x.mov",
		Bytes: 10, State: StateIngested, Latitude: &lat, DurationS: 12.5}
	id, err := s.InsertAsset(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.InsertAsset(ctx, &Asset{Source: "photos", SourceID: "U1", SHA256: "x", Kind: "photo",
		Path: "p", Bytes: 1, State: StateIngested}); err == nil {
		t.Fatal("duplicate source id accepted")
	}
	got, err := s.AssetBySHA(ctx, "abc")
	if err != nil || got.ID != id || got.Latitude == nil || *got.Latitude != lat || got.DurationS != 12.5 {
		t.Fatalf("AssetBySHA = %+v, %v", got, err)
	}
	if _, err := s.AssetBySHA(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	known, _ := s.KnownSourceIDs(ctx, "photos")
	if !known["U1"] {
		t.Fatal("U1 not known")
	}

	// Enqueue is idempotent while a job is live.
	for range 2 {
		if err := s.EnqueueJob(ctx, JobProxy, id); err != nil {
			t.Fatal(err)
		}
	}
	j, err := s.ClaimJob(ctx, JobProxy)
	if err != nil || j.AssetID != id || j.Attempts != 1 {
		t.Fatalf("claim = %+v, %v", j, err)
	}
	if _, err := s.ClaimJob(ctx, JobProxy); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second claim should find nothing, got %v", err)
	}
	// Fail with no delay: back in the queue until attempts run out.
	for attempt := 1; attempt <= 3; attempt++ {
		if err := s.FailJob(ctx, j.ID, errors.New("boom"), 0); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Millisecond)
		if attempt < 3 {
			if j, err = s.ClaimJob(ctx, JobProxy); err != nil {
				t.Fatalf("attempt %d: reclaim: %v", attempt, err)
			}
		}
	}
	st, err := s.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.JobsByState[JobFailed] != 1 || len(st.FailedJobs) != 1 {
		t.Fatalf("status = %+v", st)
	}
	if n, _ := s.RetryFailed(ctx); n != 1 {
		t.Fatalf("RetryFailed = %d", n)
	}
	j, err = s.ClaimJob(ctx, JobProxy)
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := s.ResetStaleJobs(ctx); n != 1 {
		t.Fatalf("ResetStaleJobs = %d", n)
	}
	j, _ = s.ClaimJob(ctx, JobProxy)
	if err := s.CompleteJob(ctx, j.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.UpsertProxy(ctx, &Proxy{AssetID: id, Kind: "video_720", Path: "a"}); err != nil {
		t.Fatal(err)
	}
	if err := s.UpsertProxy(ctx, &Proxy{AssetID: id, Kind: "video_720", Path: "b"}); err != nil {
		t.Fatal(err)
	}
	if err := s.SetAssetState(ctx, id, StateProxyReady); err != nil {
		t.Fatal(err)
	}
	run, _ := s.StartIngestRun(ctx, "Maps & Sky")
	if err := s.FinishIngestRun(ctx, IngestRun{ID: run, Found: 3, New: 1}); err != nil {
		t.Fatal(err)
	}

	// Reopen: migration must be a no-op and data must survive.
	s.Close()
	s, err = Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if a, err := s.GetAsset(ctx, id); err != nil || a.State != StateProxyReady {
		t.Fatalf("after reopen: %+v, %v", a, err)
	}
}

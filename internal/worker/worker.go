// Package worker drains the job queue.
package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"mapsandsky/internal/store"
)

// Handler does the work for one job kind.
type Handler func(ctx context.Context, j *store.Job) error

// Worker claims jobs one at a time. One worker is plenty on one Mac: the
// heavy lifting happens inside FFmpeg and VideoToolbox, not in Go.
type Worker struct {
	Store    store.Store
	Handlers map[string]Handler
	Log      *slog.Logger
	Idle     time.Duration // poll interval when the queue is empty
}

// Run processes jobs until ctx ends. With once=true it returns when the queue
// is empty, which is what `mas run` and a launchd timer want.
func (w *Worker) Run(ctx context.Context, once bool) (done, failed int, err error) {
	kinds := make([]string, 0, len(w.Handlers))
	for k := range w.Handlers {
		kinds = append(kinds, k)
	}
	if n, err := w.Store.ResetStaleJobs(ctx); err != nil {
		return 0, 0, err
	} else if n > 0 {
		w.Log.Info("requeued jobs left running by an earlier crash", "count", n)
	}
	idle := w.Idle
	if idle == 0 {
		idle = 10 * time.Second
	}
	for {
		if err := ctx.Err(); err != nil {
			return done, failed, nil
		}
		j, err := w.Store.ClaimJob(ctx, kinds...)
		if errors.Is(err, store.ErrNotFound) {
			if once {
				return done, failed, nil
			}
			select {
			case <-ctx.Done():
				return done, failed, nil
			case <-time.After(idle):
			}
			continue
		}
		if err != nil {
			return done, failed, err
		}
		start := time.Now()
		herr := w.safeHandle(ctx, j)
		// Record the outcome even if we are shutting down.
		bg := context.WithoutCancel(ctx)
		if herr != nil {
			failed++
			backoff := time.Duration(j.Attempts*j.Attempts) * time.Minute
			w.Log.Warn("job failed", "job", j.ID, "kind", j.Kind, "asset", j.AssetID,
				"attempt", j.Attempts, "of", j.MaxAttempts, "err", herr)
			if err := w.Store.FailJob(bg, j.ID, herr, backoff); err != nil {
				return done, failed, err
			}
			continue
		}
		done++
		w.Log.Info("job done", "job", j.ID, "kind", j.Kind, "asset", j.AssetID,
			"took", time.Since(start).Round(time.Millisecond))
		if err := w.Store.CompleteJob(bg, j.ID); err != nil {
			return done, failed, err
		}
	}
}

func (w *Worker) safeHandle(ctx context.Context, j *store.Job) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	h, ok := w.Handlers[j.Kind]
	if !ok {
		return fmt.Errorf("no handler for job kind %q", j.Kind)
	}
	return h(ctx, j)
}

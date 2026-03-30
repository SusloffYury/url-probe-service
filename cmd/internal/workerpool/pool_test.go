package workerpool

import (
	"context"
	"log/slog"
	"testing"
	"time"
)

func TestWorkerPoolBasic(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(nil, nil))
	pool := New(2, logger)
	pool.Start()
	defer pool.Stop()

	ctx := context.Background()
	ch := pool.Submit(ctx, "https://example.com")

	select {
	case res := <-ch:
		if res.URL == "" {
			t.Fatal("expected url in result")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for result")
	}
}

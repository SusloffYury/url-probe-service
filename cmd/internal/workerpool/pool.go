// Package workerpool implements a concurrent worker pool for performing
// HTTP requests (URL probing) with controlled concurrency and timeouts.
// It manages a pool of worker goroutines, job distribution, and result collection.
package workerpool

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"
	"url-probe-service/cmd/internal/models"
)

type Job struct {
	URL    string
	Result chan models.Result
}

type Pool struct {
	workers int
	jobs    chan Job
	wg      sync.WaitGroup
	logger  *slog.Logger
	mu      sync.RWMutex
	running bool

	client *http.Client
}

func New(workers int, logger *slog.Logger) *Pool {
	if logger == nil {
		panic("logger is required")
	}
	return &Pool{
		workers: workers,
		jobs:    make(chan Job, 1000),
		logger:  logger,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (p *Pool) Start() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.running {
		return
	}
	p.running = true

	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker()
	}
}

func (p *Pool) Stop() {
	p.mu.Lock()
	if !p.running {
		p.mu.Unlock()
		return
	}
	p.running = false
	close(p.jobs)
	p.mu.Unlock()

	p.wg.Wait()
}

func (p *Pool) Submit(ctx context.Context, url string) <-chan models.Result {
	ch := make(chan models.Result, 1)

	p.mu.RLock()
	if !p.running {
		p.mu.RUnlock()
		ch <- models.Result{URL: url}
		return ch
	}
	p.mu.RUnlock()

	select {
	case p.jobs <- Job{URL: url, Result: ch}:
	case <-ctx.Done():
		ch <- models.Result{URL: url}
	}

	return ch
}

func (p *Pool) worker() {
	defer p.wg.Done()

	for job := range p.jobs {
		start := time.Now()

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, job.URL, nil)
		if err != nil {
			cancel()

			p.logger.Warn("failed to create request", "url", job.URL, "error", err)

			job.Result <- models.Result{
				URL:    job.URL,
				Status: 0,
				Time:   time.Since(start),
			}
			continue
		}

		resp, err := p.client.Do(req)
		duration := time.Since(start)

		status := 0
		if resp != nil {
			status = resp.StatusCode

			if _, copyErr := io.Copy(io.Discard, resp.Body); copyErr != nil {
				p.logger.Debug("failed to drain response body", "url", job.URL, "error", copyErr)
			}

			if closeErr := resp.Body.Close(); closeErr != nil {
				p.logger.Debug("failed to close response body", "url", job.URL, "error", closeErr)
			}
		}

		if err != nil {
			p.logger.Warn("request failed", "url", job.URL, "error", err)
		}

		job.Result <- models.Result{
			URL:    job.URL,
			Status: status,
			Time:   duration,
		}
		cancel()
	}
}

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type Result struct {
	URL      string
	Status   int
	Duration time.Duration
	Err      error
}

type Options struct {
	MaxConcurrent int
	Timeout       time.Duration
	Client        *http.Client
}

// Fetch 并发抓取 urls：限制并发数、整体超时，单个 URL 失败不影响其他 URL。
func Fetch(ctx context.Context, urls []string, opt Options) ([]Result, error) {
	if opt.MaxConcurrent <= 0 {
		opt.MaxConcurrent = 10
	}
	if opt.Timeout <= 0 {
		opt.Timeout = 2 * time.Second
	}
	if opt.Client == nil {
		opt.Client = &http.Client{Timeout: opt.Timeout}
	}
	ctx, cancel := context.WithTimeout(ctx, opt.Timeout)
	defer cancel()

	sem := make(chan struct{}, opt.MaxConcurrent)
	results := make([]Result, len(urls))
	var wg sync.WaitGroup
	for i, u := range urls {
		wg.Go(func() {
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				results[i] = Result{URL: u, Err: ctx.Err()}
				return
			}
			start := time.Now()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
			if err != nil {
				results[i] = Result{URL: u, Duration: time.Since(start), Err: err}
				return
			}
			resp, err := opt.Client.Do(req)
			if err != nil {
				results[i] = Result{URL: u, Duration: time.Since(start), Err: err}
				return
			}
			defer resp.Body.Close()
			_, _ = io.Copy(io.Discard, resp.Body)
			results[i] = Result{URL: u, Status: resp.StatusCode, Duration: time.Since(start)}
			if resp.StatusCode >= http.StatusBadRequest {
				results[i].Err = fmt.Errorf("HTTP %d", resp.StatusCode)
			}
		})
	}
	wg.Wait()

	var errs []error
	for _, r := range results {
		if r.Err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", r.URL, r.Err))
		}
	}
	return results, errors.Join(errs...)
}

// RunCLI 从命令行参数读取 URL，支持 Ctrl+C 干净退出。
func RunCLI(urls []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	results, err := Fetch(ctx, urls, Options{MaxConcurrent: 10, Timeout: 2 * time.Second})
	for _, r := range results {
		if r.Err != nil {
			fmt.Printf("%s ERROR %v\n", r.URL, r.Err)
		} else {
			fmt.Printf("%s %d %v\n", r.URL, r.Status, r.Duration.Round(time.Millisecond))
		}
	}
	return err
}

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPingAllConcurrent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	urls := make([]string, 10)
	for i := range urls {
		urls[i] = srv.URL
	}
	client := &http.Client{Timeout: 2 * time.Second}
	start := time.Now()
	results := pingAll(urls, client)
	elapsed := time.Since(start)

	if len(results) != 10 {
		t.Fatalf("期望 10 条结果，得到 %d", len(results))
	}
	for _, r := range results {
		if !strings.Contains(r, "200") {
			t.Fatalf("结果异常: %s", r)
		}
	}
	if elapsed > 700*time.Millisecond {
		t.Fatalf("看起来是串行执行，总耗时 %v", elapsed)
	}
}

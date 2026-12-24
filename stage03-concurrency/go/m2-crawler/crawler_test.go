package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func TestFetch(t *testing.T) {
	before := runtime.NumGoroutine()
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(30 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))

	urls := []string{ok.URL, bad.URL, ok.URL}
	results, err := Fetch(context.Background(), urls, Options{MaxConcurrent: 10, Timeout: 2 * time.Second})
	if err == nil {
		t.Fatal("期望汇总部分失败的错误")
	}
	if len(results) != 3 {
		t.Fatalf("got %d results, want 3", len(results))
	}
	if results[0].Status != 200 || results[1].Status != 500 || results[2].Status != 200 {
		t.Fatalf("状态码异常: %+v", results)
	}
	ok.Close()
	bad.Close()
	time.Sleep(100 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before+2 {
		t.Fatalf("goroutine 泄漏: 之前 %d, 之后 %d", before, after)
	}
}

func TestFetchTimeout(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
	}))
	defer slow.Close()

	_, err := Fetch(context.Background(), []string{slow.URL}, Options{MaxConcurrent: 2, Timeout: 100 * time.Millisecond})
	if err == nil {
		t.Fatal("期望超时错误")
	}
}

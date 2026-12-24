package main

import (
	"context"
	"runtime"
	"testing"
	"time"
)

func TestFirstSuccessCancelsOthers(t *testing.T) {
	before := runtime.NumGoroutine()
	sources := []func(context.Context) (string, error){
		slow("slow-A", 3*time.Second),
		slow("slow-B", 3*time.Second),
		slow("fast-C", 20*time.Millisecond),
	}
	val, err := firstSuccess(context.Background(), sources, time.Second)
	if err != nil || val != "fast-C" {
		t.Fatalf("got (%q, %v), want fast-C", val, err)
	}
	time.Sleep(50 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before {
		t.Fatalf("存在 goroutine 泄漏: 之前 %d, 之后 %d", before, after)
	}
}

func TestFirstSuccessTimeout(t *testing.T) {
	sources := []func(context.Context) (string, error){
		slow("slow-A", 2*time.Second),
	}
	_, err := firstSuccess(context.Background(), sources, 30*time.Millisecond)
	if err == nil {
		t.Fatal("期望超时错误")
	}
}

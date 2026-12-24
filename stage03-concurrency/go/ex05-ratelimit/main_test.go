package main

import (
	"context"
	"testing"
	"time"
)

func TestChannelLimiterRate(t *testing.T) {
	lim := newChannelLimiter(5, 1)
	start := time.Now()
	for range 3 {
		if err := lim.Wait(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	// 第 1 个立即通过，后 2 个各等待约 200ms
	if elapsed := time.Since(start); elapsed < 350*time.Millisecond {
		t.Fatalf("限流未生效，耗时仅 %v", elapsed)
	}
}

func TestXRateLimiter(t *testing.T) {
	start := time.Now()
	if err := xrateLimiter(context.Background(), 5, 1, 3); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed < 350*time.Millisecond {
		t.Fatalf("限流未生效，耗时仅 %v", elapsed)
	}
}

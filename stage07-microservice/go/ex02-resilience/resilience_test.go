package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryOnlyRetryable(t *testing.T) {
	calls := 0
	err := Retry(context.Background(), 3, time.Millisecond, func(ctx context.Context) error {
		calls++
		return &RetryableError{Err: errors.New("temporary")}
	})
	if err == nil || calls != 3 {
		t.Fatalf("期望重试 3 次, 实际 %d 次, err=%v", calls, err)
	}

	calls = 0
	err = Retry(context.Background(), 3, time.Millisecond, func(ctx context.Context) error {
		calls++
		return errors.New("permanent")
	})
	if err == nil || calls != 1 {
		t.Fatalf("不可重试错误应只调用 1 次, 实际 %d 次", calls)
	}
}

func TestCircuitBreaker(t *testing.T) {
	b := NewBreaker(2, 40*time.Millisecond)
	fail := func() error { return errors.New("down") }
	_ = b.Do(fail)
	_ = b.Do(fail)
	if err := b.Do(fail); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("期望熔断打开, 得到 %v", err)
	}
	if b.State() != Open {
		t.Fatal("状态应为 Open")
	}
	time.Sleep(50 * time.Millisecond)
	if b.State() != HalfOpen {
		t.Fatal("超时后状态应为 HalfOpen")
	}
	if err := b.Do(func() error { return nil }); err != nil {
		t.Fatalf("半开探测应放行: %v", err)
	}
	if b.State() != Closed {
		t.Fatal("探测成功后应恢复 Closed")
	}
}

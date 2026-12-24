package main

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/time/rate"
)

// channelLimiter 用带缓冲 channel 实现令牌桶：每 interval 放入一个令牌，桶容量 burst。
type channelLimiter struct {
	tokens   chan struct{}
	interval time.Duration
}

func newChannelLimiter(perSecond, burst int) *channelLimiter {
	l := &channelLimiter{
		tokens:   make(chan struct{}, burst),
		interval: time.Second / time.Duration(perSecond),
	}
	for range burst {
		l.tokens <- struct{}{}
	}
	go func() {
		ticker := time.NewTicker(l.interval)
		defer ticker.Stop()
		for range ticker.C {
			select {
			case l.tokens <- struct{}{}:
			default:
			}
		}
	}()
	return l
}

func (l *channelLimiter) Wait(ctx context.Context) error {
	select {
	case <-l.tokens:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// xrateLimiter 使用 golang.org/x/time/rate 实现同样的速率限制。
func xrateLimiter(ctx context.Context, perSecond, burst, n int) error {
	lim := rate.NewLimiter(rate.Limit(perSecond), burst)
	for range n {
		if err := lim.Wait(ctx); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	ctx := context.Background()
	lim := newChannelLimiter(5, 5)
	start := time.Now()
	for range 7 {
		if err := lim.Wait(ctx); err != nil {
			panic(err)
		}
		fmt.Println("channelLimiter:", time.Since(start).Round(time.Millisecond))
	}

	start = time.Now()
	if err := xrateLimiter(ctx, 5, 5, 7); err != nil {
		panic(err)
	}
	fmt.Println("x/time/rate 7 次耗时:", time.Since(start).Round(time.Millisecond))
}

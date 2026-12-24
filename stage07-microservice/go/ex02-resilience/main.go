package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	breaker := NewBreaker(3, 5*time.Second)
	attempts := 0
	fn := func() error {
		attempts++
		return Retry(context.Background(), 3, 20*time.Millisecond, func(ctx context.Context) error {
			if attempts < 3 {
				return &RetryableError{Err: fmt.Errorf("临时错误 %d", attempts)}
			}
			return nil
		})
	}
	fmt.Println("结果:", breaker.Do(fn), "尝试次数:", attempts)
}

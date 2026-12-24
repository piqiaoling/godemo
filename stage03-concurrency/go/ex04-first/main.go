package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// firstSuccess 并发查询三个数据源，返回第一个成功的结果。
// 所有 goroutine 共享同一个可取消的 ctx，函数返回时取消，保证其余 goroutine 退出。
func firstSuccess(ctx context.Context, sources []func(context.Context) (string, error), timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	results := make(chan string, len(sources))
	errs := make(chan error, len(sources))

	var wg sync.WaitGroup
	for _, src := range sources {
		wg.Go(func() {
			v, err := src(ctx)
			if err != nil {
				errs <- err
				return
			}
			results <- v
		})
	}
	go func() {
		wg.Wait()
		close(results)
		close(errs)
	}()

	var firstErr error
	for results != nil || errs != nil {
		select {
		case v, ok := <-results:
			if !ok {
				results = nil
				continue
			}
			return v, nil
		case err, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			firstErr = errors.Join(firstErr, err)
		case <-ctx.Done():
			if firstErr != nil {
				return "", errors.Join(firstErr, ctx.Err())
			}
			return "", ctx.Err()
		}
	}
	if firstErr != nil {
		return "", firstErr
	}
	return "", ctx.Err()
}

func slow(name string, delay time.Duration) func(context.Context) (string, error) {
	return func(ctx context.Context) (string, error) {
		select {
		case <-time.After(delay):
			return name, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

func main() {
	before := runtime.NumGoroutine()
	sources := []func(context.Context) (string, error){
		slow("slow-A", 5*time.Second),
		slow("slow-B", 6*time.Second),
		slow("fast-C", 50*time.Millisecond),
	}
	val, err := firstSuccess(context.Background(), sources, time.Second)
	fmt.Println(val, err)
	time.Sleep(50 * time.Millisecond)
	fmt.Printf("goroutine 数量: 之前 %d, 之后 %d\n", before, runtime.NumGoroutine())
}

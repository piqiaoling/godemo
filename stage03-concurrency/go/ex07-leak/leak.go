package leak

import (
	"context"
	"runtime"
	"time"
)

// Leaky 必然泄漏：每次调用启动一个 goroutine 向无缓冲 channel 发送，
// 但没有接收方，也没有退出条件，goroutine 会永久阻塞。
func Leaky(n int) {
	ch := make(chan int)
	for i := range n {
		go func(v int) { ch <- v }(i)
	}
}

// Fixed 通过带缓冲 channel 或 ctx 取消保证 goroutine 全部退出。
func Fixed(ctx context.Context, n int) {
	ch := make(chan int, n)
	for i := range n {
		go func(v int) {
			select {
			case ch <- v:
			case <-ctx.Done():
			}
		}(i)
	}
	for range n {
		select {
		case <-ch:
		case <-ctx.Done():
			return
		}
	}
}

// GoroutineCount 等待短暂的调度后返回当前 goroutine 数量，便于在测试中对比。
func GoroutineCount() int {
	time.Sleep(30 * time.Millisecond)
	runtime.GC()
	return runtime.NumGoroutine()
}

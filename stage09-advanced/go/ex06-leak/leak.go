package leak

import (
	"context"
	"runtime"
	"time"
)

// Leaky 故意泄漏：无接收者的 channel 发送会永久阻塞 goroutine。
func Leaky(n int) {
	ch := make(chan int)
	for i := range n {
		go func(v int) { ch <- v }(i)
	}
}

// Fixed 用 ctx 取消保证 goroutine 退出。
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

func settle() int {
	time.Sleep(50 * time.Millisecond)
	runtime.GC()
	return runtime.NumGoroutine()
}

// Detect 比较执行前后的 goroutine 数量，返回是否检测到泄漏（供测试或 CI 使用）。
func Detect(fn func()) bool {
	before := settle()
	fn()
	return settle() > before+2
}

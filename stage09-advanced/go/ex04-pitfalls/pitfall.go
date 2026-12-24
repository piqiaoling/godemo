package pitfalls

import "sync"

type MyError struct{ Msg string }

func (e *MyError) Error() string { return e.Msg }

// PointerReceiver 的方法集只有 *PointerReceiver 能用接口满足。
type PointerReceiver struct{ N int }

func (p *PointerReceiver) Inc() { p.N++ }

type Counter interface{ Inc() }

// SafeCounter 含 Mutex，必须用指针传递，否则拷贝锁。
type SafeCounter struct {
	mu sync.Mutex
	n  int
}

func (c *SafeCounter) Add() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

package counter

import (
	"sync"
	"sync/atomic"
)

// MutexCounter 用 Mutex 保护普通整数。
type MutexCounter struct {
	mu sync.Mutex
	n  int64
}

func (c *MutexCounter) Add(delta int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n += delta
}

func (c *MutexCounter) Value() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

// AtomicCounter 用 atomic.Int64 实现无锁计数。
type AtomicCounter struct {
	n atomic.Int64
}

func (c *AtomicCounter) Add(delta int64) {
	c.n.Add(delta)
}

func (c *AtomicCounter) Value() int64 {
	return c.n.Load()
}

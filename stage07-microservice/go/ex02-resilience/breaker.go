package main

import (
	"errors"
	"sync"
	"time"
)

var ErrCircuitOpen = errors.New("circuit breaker is open")

type State int

const (
	Closed State = iota
	Open
	HalfOpen
)

type Breaker struct {
	mu            sync.Mutex
	failureLimit  int
	resetTimeout  time.Duration
	state         State
	failures      int
	openedAt      time.Time
	halfOpenProbe bool
}

func NewBreaker(failureLimit int, resetTimeout time.Duration) *Breaker {
	return &Breaker{failureLimit: failureLimit, resetTimeout: resetTimeout, state: Closed}
}

func (b *Breaker) State() State {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.transition()
	return b.state
}

func (b *Breaker) transition() {
	if b.state == Open && time.Since(b.openedAt) >= b.resetTimeout {
		b.state = HalfOpen
		b.halfOpenProbe = false
	}
}

func (b *Breaker) Allow() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.transition()
	switch b.state {
	case Closed:
		return nil
	case Open:
		return ErrCircuitOpen
	case HalfOpen:
		if b.halfOpenProbe {
			return ErrCircuitOpen
		}
		b.halfOpenProbe = true
		return nil
	}
	return nil
}

func (b *Breaker) Record(success bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch b.state {
	case Closed:
		if success {
			b.failures = 0
		} else {
			b.failures++
			if b.failures >= b.failureLimit {
				b.state = Open
				b.openedAt = time.Now()
			}
		}
	case HalfOpen:
		b.halfOpenProbe = false
		if success {
			b.state = Closed
			b.failures = 0
		} else {
			b.state = Open
			b.openedAt = time.Now()
		}
	}
}

func (b *Breaker) Do(fn func() error) error {
	if err := b.Allow(); err != nil {
		return err
	}
	err := fn()
	b.Record(err == nil)
	return err
}

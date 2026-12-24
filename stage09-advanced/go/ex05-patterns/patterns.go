package patterns

import (
	"net/http"
	"sync"
	"time"
)

// 1. 函数式选项：代替默认参数
type Server struct {
	Addr    string
	Timeout time.Duration
	Debug   bool
}

type Option func(*Server)

func WithTimeout(d time.Duration) Option {
	return func(s *Server) { s.Timeout = d }
}

func WithDebug(on bool) Option {
	return func(s *Server) { s.Debug = on }
}

func NewServer(addr string, opts ...Option) *Server {
	s := &Server{Addr: addr, Timeout: 30 * time.Second}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// 2. 中间件：一个函数签名表达装饰器、责任链、AOP
type Middleware func(http.Handler) http.Handler

func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

func WithHeader(key, value string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(key, value)
			next.ServeHTTP(w, r)
		})
	}
}

// 3. 发布订阅：channel + 回调，退出时关闭 channel 并等待
type Bus struct {
	mu     sync.RWMutex
	subs   map[chan string]struct{}
	closed bool
	wg     sync.WaitGroup
}

func NewBus() *Bus {
	return &Bus{subs: make(map[chan string]struct{})}
}

func (b *Bus) Subscribe() (<-chan string, func()) {
	ch := make(chan string, 4)
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		close(ch)
		return ch, func() {}
	}
	b.subs[ch] = struct{}{}
	b.mu.Unlock()
	return ch, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if _, ok := b.subs[ch]; ok {
			delete(b.subs, ch)
			close(ch)
		}
	}
}

func (b *Bus) Publish(msg string) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for ch := range b.subs {
		select {
		case ch <- msg:
		default: // 慢订阅者不阻塞发布者
		}
	}
}

func (b *Bus) Close() {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.closed = true
	for ch := range b.subs {
		close(ch)
		delete(b.subs, ch)
	}
	b.mu.Unlock()
	b.wg.Wait()
}

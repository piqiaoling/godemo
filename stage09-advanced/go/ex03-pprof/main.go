package main

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"os"
	"strings"
	"sync"
	"time"
)

var cache sync.Map

// SlowReport 故意写慢：反复拼接字符串并用线性查找统计，分配多、耗时长。
func SlowReport(n int, keyword string) string {
	var s string
	for i := range n {
		s += fmt.Sprintf("item-%d:%s;", i, keyword)
	}
	count := strings.Count(s, keyword)
	return fmt.Sprintf("items=%d matches=%d len=%d", n, count, len(s))
}

// FastReport 用 Builder 预分配并一次统计，避免重复扫描与反复分配。
func FastReport(n int, keyword string) string {
	var b strings.Builder
	b.Grow(n * (len(keyword) + 12))
	for i := range n {
		fmt.Fprintf(&b, "item-%d:%s;", i, keyword)
	}
	s := b.String()
	return fmt.Sprintf("items=%d matches=%d len=%d", n, strings.Count(s, keyword), len(s))
}

func report(n int, keyword string) string {
	if n <= 0 || n > 10000 {
		n = 200
	}
	key := fmt.Sprintf("%d|%s", n, keyword)
	if v, ok := cache.Load(key); ok {
		return v.(string)
	}
	slow := os.Getenv("SLOW") == "1"
	out := FastReport(n, keyword)
	if slow {
		out = SlowReport(n, keyword)
	}
	cache.Store(key, out)
	return out
}

func main() {
	http.HandleFunc("GET /report", func(w http.ResponseWriter, r *http.Request) {
		var n int
		fmt.Sscanf(r.URL.Query().Get("n"), "%d", &n)
		_, _ = w.Write([]byte(report(n, r.URL.Query().Get("q"))))
	})
	// pprof 已注册到 http.DefaultServeMux，采集：
	// go tool pprof -http=:8081 http://127.0.0.1:6060/debug/pprof/profile?seconds=10
	srv := &http.Server{Addr: ":6060", ReadHeaderTimeout: 5 * time.Second}
	_ = srv.ListenAndServe()
}

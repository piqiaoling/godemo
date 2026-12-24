package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"time"
)

// pingAll 并发请求 urls，返回每个 URL 的状态或错误。
func pingAll(urls []string, client *http.Client) []string {
	results := make([]string, len(urls))
	var wg sync.WaitGroup
	for i, u := range urls {
		wg.Go(func() {
			resp, err := client.Get(u)
			if err != nil {
				results[i] = fmt.Sprintf("%s: ERROR %v", u, err)
				return
			}
			defer resp.Body.Close()
			_, _ = io.Copy(io.Discard, resp.Body)
			results[i] = fmt.Sprintf("%s: %d", u, resp.StatusCode)
		})
	}
	wg.Wait()
	return results
}

func demoURLs() ([]string, func()) {
	servers := make([]*httptest.Server, 10)
	urls := make([]string, 10)
	for i := range servers {
		delay := time.Duration(i%3+1) * 100 * time.Millisecond
		servers[i] = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(delay)
			w.WriteHeader(http.StatusOK)
		}))
		urls[i] = servers[i].URL
	}
	return urls, func() {
		for _, s := range servers {
			s.Close()
		}
	}
}

func main() {
	urls, cleanup := demoURLs()
	defer cleanup()
	if len(os.Args) > 1 {
		urls = os.Args[1:]
	}
	client := &http.Client{Timeout: 2 * time.Second}
	start := time.Now()
	for _, line := range pingAll(urls, client) {
		fmt.Println(line)
	}
	fmt.Printf("总耗时: %v\n", time.Since(start))
}

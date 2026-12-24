package main

import (
	"fmt"
	"sync"
)

// pipeline 依次经过生成、求平方、求和三个阶段，每个阶段的 goroutine 都会退出。
func pipeline(n int) int {
	gen := make(chan int)
	squared := make(chan int)

	var wg sync.WaitGroup
	wg.Go(func() {
		defer close(gen)
		for i := 1; i <= n; i++ {
			gen <- i
		}
	})
	wg.Go(func() {
		defer close(squared)
		for v := range gen {
			squared <- v * v
		}
	})

	sum := 0
	for v := range squared {
		sum += v
	}
	wg.Wait()
	return sum
}

func main() {
	fmt.Println(pipeline(10))
}

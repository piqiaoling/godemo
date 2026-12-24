package main

import (
	"fmt"
	"sync"
)

// run 启动 workerCount 个 worker 处理 jobs，全部处理完后关闭 results 并返回。
func run(jobs []int, workerCount int) []int {
	jobsCh := make(chan int)
	resultsCh := make(chan int)

	var wg sync.WaitGroup
	for w := 0; w < workerCount; w++ {
		wg.Go(func() {
			for job := range jobsCh {
				resultsCh <- job * job
			}
		})
	}
	go func() {
		for _, job := range jobs {
			jobsCh <- job
		}
		close(jobsCh)
		wg.Wait()
		close(resultsCh)
	}()

	var results []int
	for r := range resultsCh {
		results = append(results, r)
	}
	return results
}

func main() {
	jobs := make([]int, 20)
	for i := range jobs {
		jobs[i] = i + 1
	}
	fmt.Println(run(jobs, 3))
}

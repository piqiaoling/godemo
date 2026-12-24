package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法: go run ./stage03-concurrency/go/m2-crawler <url>...")
		return
	}
	if err := RunCLI(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "部分请求失败:", err)
		os.Exit(1)
	}
}

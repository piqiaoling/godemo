// 函数：多返回值、可变参数、闭包、defer。
//
// 运行：go run ./stage01-basics/go/funcs
package main

import (
	"errors"
	"fmt"
	"strings"
)

// Go 用"多返回值 + error"代替 C# 的 TryParse(out ...) 和异常。
// 惯例：error 永远是最后一个返回值；出错时其他返回值给零值。
func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("divisor is zero")
	}
	return a / b, nil
}

// 命名返回值：常用于 defer 里统一处理（关资源、recover）。
func ParseKV(s string) (key, val string, err error) {
	parts := strings.SplitN(s, "=", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid %q", s)
	}
	key, val = parts[0], parts[1]
	return // "裸 return"：返回 key / val / err 的当前值（可读性差，适度使用）
}

// 可变参数 ≈ C# 的 params。
func Sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	// if 可以带初始化语句：q、err 只在这个 if / else 链里可见
	if q, err := Divide(6, 3); err == nil {
		fmt.Println("6/3 =", q)
	}
	if _, err := Divide(1, 0); err != nil {
		fmt.Println("error:", err)
	}

	// 用 _ 丢弃不需要的返回值 ≈ C# 的 discard
	k, v, err := ParseKV("a=b")
	fmt.Println(k, v, err)

	fmt.Println(Sum(1, 2, 3), Sum([]int{4, 5}...)) // 切片后加 ... 表示展开传入

	// 闭包：函数是值；闭包捕获的是变量本身，而不是它的副本
	counter := func() func() int {
		n := 0
		return func() int {
			n++
			return n
		}
	}()
	fmt.Println(counter(), counter()) // 1 2

	// defer：所在函数返回前执行，后进先出 ≈ C# 的 using / finally
	// 参数在 defer 语句执行时就求值（不是在真正调用时）。
	defer fmt.Println("deferred 1")
	defer fmt.Println("deferred 2")
	fmt.Println("main body")
}

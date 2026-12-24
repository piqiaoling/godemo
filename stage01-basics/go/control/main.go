// 控制流：Go 只有 for 一种循环关键字，没有 while / foreach / do。
//
// 运行：go run ./stage01-basics/go/control
package main

import "fmt"

func main() {
	// 经典 for
	for i := 0; i < 3; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// 相当于 while
	n := 1
	for n < 100 {
		n *= 2
	}
	fmt.Println("第一个 >= 100 的 2 的幂:", n)

	// 相当于 foreach：range 可以遍历切片、数组、map、字符串、channel
	names := []string{"Ada", "Linus", "Ken"}
	for i, name := range names {
		fmt.Println(i, name)
	}

	// Go 1.22+：range 整数，等价于 for i := 0; i < 3; i++
	for i := range 3 {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// switch：默认不穿透（不需要 break）；case 可以是任意表达式
	switch score := 87; { // 带初始化语句，score 在整个 switch 内可见
	case score >= 90:
		fmt.Println("A")
	case score >= 60:
		fmt.Println("B")
	default:
		fmt.Println("C")
	}

	// 一个 case 可以列多个值；确实需要穿透时才写 fallthrough（很少用）
	switch sys := "linux"; sys {
	case "linux", "darwin":
		fmt.Println("unix-like")
	default:
		fmt.Println("other")
	}

	// 标签：break / continue 可以作用于外层循环（C# 要用 goto 或标志变量）
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue outer
			}
			fmt.Print(i, j, " ")
		}
	}
	fmt.Println()
}

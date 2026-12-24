// 泛型入门（Go 1.18+）。
//
// 对照 C#：Go 的泛型功能更窄——没有协变/逆变，约束只能是接口。
// Go 1.27 起，方法也可以有自己的类型参数。
//
// 运行：go run ./stage01-basics/go/generics
package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// [T cmp.Ordered]：类型参数 + 约束。T 只能是支持 < > 的类型（整数、浮点、字符串）。
// 对照 C#：where T : IComparable<T>
func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// 约束也可以是自定义接口：既能写方法，也能写类型集合（~T 表示"底层类型是 T 的所有类型"）。
type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](xs []T) T {
	var total T // 零值
	for _, x := range xs {
		total += x
	}
	return total
}

// 泛型类型
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

// Go 1.27+：方法可以声明自己的类型参数（"泛型方法"）。
// 限制：接口里的方法不能带类型参数，泛型方法也不能用来实现接口。
func (s *Stack[T]) Map[U any](f func(T) U) []U {
	out := make([]U, 0, len(s.items))
	for _, item := range s.items {
		out = append(out, f(item))
	}
	return out
}

func main() {
	fmt.Println(Max(3, 7), Max("a", "b"), Max(1.5, 2.5)) // 实参类型自动推断
	fmt.Println(Sum([]int{1, 2, 3}), Sum([]float64{0.5, 0.25}))

	s := &Stack[string]{}
	s.Push("a")
	s.Push("b")
	fmt.Println(s.Map(strings.ToUpper))
	top, ok := s.Pop() // 多返回值的调用只能单独使用，不能和其他参数混在同一个 Println 里
	fmt.Println(top, ok)

	// 实际业务里优先用标准库的泛型工具（slices / maps / cmp），而不是自己写循环
	nums := []int{5, 1, 4}
	slices.Sort(nums)
	fmt.Println(nums, slices.Contains(nums, 4), slices.Max(nums))
}

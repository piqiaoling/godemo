package main

import (
	"fmt"
	"testing"
)

// 表驱动测试：Go 最常见的测试写法。对照 C# 的 [Theory] + [InlineData]。
// 运行：go test ./stage01-basics/go/generics -v
func TestMax(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{"a bigger", 3, 1, 3},
		{"b bigger", 1, 3, 3},
		{"equal", 2, 2, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel() // Go 1.22+ 循环变量每次迭代都是独立的，所以在这里捕获 tt 是安全的
			if got := Max(tt.a, tt.b); got != tt.want {
				t.Errorf("Max(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

// Example 测试：带 "// Output:" 注释的示例会真的执行，并比对输出。
// 它同时出现在 go doc 里，是 Go 的"可运行文档"。
func ExampleSum() {
	fmt.Println(Sum([]int{1, 2, 3}))
	// Output: 6
}

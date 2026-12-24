// 接口：隐式实现 —— 不需要 ": IShape"，也不需要 implements 关键字。
//
// 运行：go run ./stage01-basics/go/interfaces
package main

import "fmt"

// 接口通常定义在"使用方"这一侧，而且越小越好。
// Go 谚语：The bigger the interface, the weaker the abstraction.
type Shape interface {
	Area() float64
}

// Rect 没有任何地方写明"它实现了 Shape"——方法签名对得上就算实现（结构化类型）。
// 所以你可以为已有类型（甚至是标准库的类型）事后定义接口，不需要改它的代码。
type Rect struct{ W, H float64 }

func (r Rect) Area() float64 { return r.W * r.H }

type Circle struct{ R float64 }

func (c Circle) Area() float64 { return 3.14159 * c.R * c.R }

func TotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

func describe(s Shape) {
	// 类型断言 ≈ C# 的 `is` 模式匹配：if (s is Rect r)
	if r, ok := s.(Rect); ok {
		fmt.Printf("rect %.0fx%.0f\n", r.W, r.H)
		return
	}
	// type switch ≈ C# 的 switch 表达式 + 类型模式
	switch v := s.(type) {
	case Circle:
		fmt.Printf("circle r=%v\n", v.R) // 这里 v 已经是 Circle 类型
	default:
		fmt.Printf("unknown %T\n", v)
	}
}

func main() {
	shapes := []Shape{Rect{3, 4}, Circle{1}}
	fmt.Println(TotalArea(shapes))
	describe(shapes[0])
	describe(shapes[1])

	// any 是 interface{} 的别名：能装任何值，但取出来必须断言 ≈ C# 的 object 装箱
	var v any = 42
	if n, ok := v.(int); ok {
		fmt.Println("int:", n)
	}
}

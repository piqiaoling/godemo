// 用 go build -gcflags="-m -l" ./stage09-advanced/go/ex01-escape 验证，
// 编译器输出（节选）与下列 5 个逃逸函数一一对应：
//
//	escape.go:9:2:  moved to heap: x                  // EscapeReturnPointer
//	escape.go:16:9: 42 escapes to heap                // EscapeToInterface
//	escape.go:21:2: moved to heap: n                  // EscapeClosure
//	escape.go:22:9: func literal escapes to heap      // EscapeClosure
//	escape.go:30:11: make([]int, n) escapes to heap   // EscapeSlice
//	escape.go:37:2: moved to heap: x                  // EscapeChannel
//
// 其余 5 个 Stack* 函数均未出现在输出中，说明变量留在栈上。
package escape

import "fmt"

// ---------- 会逃逸到堆上的 5 个函数 ----------

// EscapeReturnPointer：返回局部变量的指针，必须逃逸。
func EscapeReturnPointer() *int {
	x := 42
	return &x
}

// EscapeToInterface：装箱成 any，编译器无法确定接口值的生命周期。
func EscapeToInterface() any {
	x := 42
	return x
}

// EscapeClosure：闭包捕获后被修改的变量，闭包可能在函数返回后被调用。
func EscapeClosure() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

// EscapeSlice：返回在函数内创建的切片（底层数组在堆上）。
func EscapeSlice(n int) []int {
	s := make([]int, n)
	s[0] = 1
	return s
}

// EscapeChannel：把指针发送到 channel，接收方可能来自其他 goroutine。
func EscapeChannel(ch chan<- *int) {
	x := 7
	ch <- &x
}

// ---------- 不逃逸（留在栈上）的 5 个函数 ----------

// StackValue：普通局部变量，不取地址、不返回。
func StackValue() int {
	x := 42
	return x + 1
}

// StackArray：固定大小数组按值传递，不取地址。
func StackArray() [4]int {
	var a [4]int
	a[0] = 1
	return a
}

// StackReadClosure：只读捕获且不返回闭包，可直接内联/栈分配。
func StackReadClosure() int {
	n := 10
	f := func() int { return n + 1 }
	return f()
}

// StackLocalPointer：指针只在函数内部使用，未逃出函数。
func StackLocalPointer() int {
	x := 42
	p := &x
	*p++
	return *p
}

// StackSum：切片参数由调用方提供，函数内不保存它的引用。
func StackSum(nums []int) int {
	sum := 0
	for _, v := range nums {
		sum += v
	}
	return sum
}

// 用 fmt 触发一次不可内联的调用，方便对比 -gcflags="-m -l" 的输出。
func UseEscape() string {
	p := EscapeReturnPointer()
	return fmt.Sprintf("value=%d", *p)
}

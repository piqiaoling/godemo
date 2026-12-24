// 变量、常量、类型与零值。
//
// 对照 C#：
//   - var a int = 10  ≈  int a = 10;  （Go 的类型写在名字后面）
//   - c := 10         ≈  var c = 10;  （短变量声明，只能在函数内）
//   - 没有未初始化的变量：每个变量都有零值，声明后即可使用。
//
// 运行：go run ./stage01-basics/go/vars
package main

import "fmt"

// 包级声明只能用 var / const（:= 只能用在函数内部）。
// 标识符首字母大写 = 导出（相当于 public），小写 = 仅包内可见。
const AppName = "godemo"

var Version = "0.1.0"

// Weekday 是一个"新类型"而不是别名：不能直接与 int 混用，必须显式转换。
type Weekday int

var weekdayNames = [...]string{"Sunday", "Monday", "Tuesday"}

// iota：从 0 开始，每往下一行 +1。这是 Go 里模拟 C# enum 的惯用写法。
const (
	Sunday  Weekday = iota // 0
	Monday                 // 1
	Tuesday                // 2
)

// String 实现 fmt.Stringer：Println 打印 Weekday 时会自动调用它。
func (d Weekday) String() string { return weekdayNames[d] }

func main() {
	// 1) 三种声明方式
	var a int = 10 // 完整写法
	var b = 10     // 类型推断：int
	c := 10        // 短变量声明（最常用），只能在函数内
	fmt.Println(a, b, c)

	// 2) 零值：string 是 ""，数值是 0，bool 是 false，指针/切片/map 等是 nil
	var (
		s   string  // ""
		f   float64 // 0
		ok  bool    // false
		ptr *int    // nil
		i64 int64   // 0
	)
	fmt.Println(s == "", f, ok, ptr == nil)

	// 3) 类型转换必须显式（C# 里 int 可以隐式转成 long，Go 不行）
	i64 = int64(c)
	f = float64(a) / 3
	fmt.Println(i64, f)

	// 4) 未使用的局部变量是编译错误（C# 里只是警告）
	// unused := 1 // 取消注释 → declared and not used: unused

	// 5) 常量在编译期求值，而且可以保持"无类型"参与运算，精度远超 float64
	const Big = 1 << 62
	fmt.Println(float64(Big) / 1e18)

	fmt.Println(AppName, Version, Sunday, Monday, Tuesday)
}

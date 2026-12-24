// 最小 Go 程序。
//
// 对照 C#：
//   - 不需要 class / namespace / using System；
//   - 同一目录下的所有 .go 文件必须声明同一个 package；
//   - 可执行程序 = package main + func main()，一个目录只能有一个 main。
//
// 运行：go run ./stage01-basics/go/hello
package main

import "fmt"

func main() {
	fmt.Println("Hello, Go!")
}

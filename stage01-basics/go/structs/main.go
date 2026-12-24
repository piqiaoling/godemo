// struct、方法、组合（embedding）。Go 没有 class，也没有继承。
//
// 运行：go run ./stage01-basics/go/structs
package main

import "fmt"

// struct + 方法 就是 Go 的"类"。
// 没有构造函数，惯例是写一个 NewXxx 函数（返回指针或值都可以，大结构体习惯返回指针）。
type User struct {
	ID    int
	Name  string // 首字母大写 = 导出字段（JSON 序列化只处理导出字段）
	email string // 小写 = 仅包内可见
}

func NewUser(id int, name, email string) *User {
	return &User{ID: id, Name: name, email: email}
}

// 值接收者：(u User) 拿到的是副本。适合只读、体积小的类型。
func (u User) DisplayName() string {
	if u.email == "" {
		return u.Name
	}
	return fmt.Sprintf("%s <%s>", u.Name, u.email)
}

// 指针接收者：可以修改原对象。需要修改、或结构体较大时用它。
// 惯例：同一个类型的方法尽量统一用一种接收者。
func (u *User) Rename(name string) { u.Name = name }

// Admin "继承" User —— 实际是嵌入（组合）：Admin 拥有 User 的字段和方法。
// 对照 C#：class Admin : User 是继承（is-a）；Go 的嵌入是 has-a + 方法提升。
type Admin struct {
	User // 匿名嵌入字段，字段名就是类型名 User
	Role string
}

func main() {
	u := NewUser(1, "Ada", "ada@example.com")
	fmt.Println(u.DisplayName())

	u.Rename("Ada Lovelace") // u 是 *User；如果是值变量，Go 会自动取地址
	fmt.Println(u.DisplayName())

	a := Admin{User: *u, Role: "root"}
	fmt.Println(a.Role, a.DisplayName()) // a.DisplayName() 是 a.User.DisplayName() 的快捷写法
	fmt.Println(a.Name, a.User.Name)     // 提升后的字段，两种写法等价

	// &T{} 得到指针，T{} 得到值。没有 new / delete，内存由 GC 管理。
	p := &User{ID: 2, Name: "Linus"}
	fmt.Println(p.ID, p.Name)
}

# 阶段 1：Go 语法速通（对照 C#，附 Python 入门）

> 预计 3 天，每天约 3 小时。配套代码：[`go/`](go/)、[`py/`](py/)。
> 总览见 [学习计划](../docs/00-学习计划.md)，查询见 [对照速查](../docs/01-Go与.NET对照速查.md)。

## 学完能做到

- 读懂任何一个不含并发的 Go 源文件。
- 写出带方法、接口和泛型的小工具包，并配上表驱动测试。
- 用 Python 写出等价的小程序，理解两种语言在类型上的根本差异。

## 本阶段代码怎么跑

```bash
go run ./stage01-basics/go/hello                 # 运行某个示例
go test ./... -v                                 # 运行全部测试
uv run python stage01-basics/py/s01_basics.py    # 运行 Python 示例
uv run pytest -q stage01-basics                  # 运行 Python 测试
```

已有示例：

| Go | 演示内容 | Python | 演示内容 |
|---|---|---|---|
| [`go/hello`](go/hello/main.go) | 最小程序 | [`s01_hello.py`](py/s01_hello.py) | 最小程序 |
| [`go/vars`](go/vars/main.go) | 变量、常量、iota、零值 | [`s01_basics.py`](py/s01_basics.py) | 变量、集合、控制流、函数 |
| [`go/control`](go/control/main.go) | for、range、switch、标签 | [`s01_classes.py`](py/s01_classes.py) | 类、dataclass、Protocol |
| [`go/funcs`](go/funcs/main.go) | 多返回值、闭包、defer | [`test_s01_basics.py`](py/test_s01_basics.py) | pytest 入门 |
| [`go/structs`](go/structs/main.go) | struct、方法、嵌入 | | |
| [`go/interfaces`](go/interfaces/main.go) | 接口、类型断言、type switch | | |
| [`go/generics`](go/generics/main.go) | 泛型；同目录有测试 | | |

两条目录约定，贯穿整个仓库：

- **Go**：一个目录只能有一个 `main` 函数，所以每个可运行示例各占一个子目录。练习请写成 `go/exNN-名称/main.go`。
- **Python**：pytest 要求模块名在仓库内唯一，所以文件名带阶段前缀，如 `s01_fizzbuzz.py`、`test_s01_fizzbuzz.py`。

---

## 第一部分：Go 知识点

### 1.1 程序结构：module、package、文件

- **module** 是依赖管理的单位，由根目录的 `go.mod` 定义。本仓库的模块名是 `godemo`。
- **package** 是编译的单位。一个目录就是一个包，目录下所有 `.go` 文件的 `package` 声明必须相同。
- **import 路径 = 模块名 + 子目录**，例如 `godemo/stage01-basics/go/generics`。引用时用包名：`fmt.Println`。
- 包名惯例：全小写、单个词、不用下划线，与目录名一致。
- 可执行程序 = `package main` + `func main()`。没有命令行参数，用 `os.Args` 或标准库 `flag` 包获取。
- **首字母大写即导出**。没有 `public` / `private` 关键字。
- 编译器很严格：未使用的 import 和未使用的局部变量都是**编译错误**。
- `go run` 编译到临时目录并运行，不留文件；`go build` 在当前目录产出 `.exe`。

| | C# | Go | Python |
|---|---|---|---|
| 组织单位 | namespace、项目、程序集 | module、package（目录） | module（文件）、package（目录） |
| 命名空间与目录的关系 | 无关 | 完全一致 | 完全一致 |
| 入口 | `Main` 或顶级语句 | `package main` + `func main()` | 顶层代码；惯例写在 `if __name__ == "__main__":` 里 |
| 可见性 | 六种访问修饰符 | 首字母大小写 | `_` 前缀的约定 |

### 1.2 变量、类型、常量

示例：[`go/vars`](go/vars/main.go)。

```go
var a int = 10 // 完整写法，类型写在名字后面
var b = 10     // 类型推断
c := 10        // 短变量声明，最常用，只能在函数内
```

- **零值**：Go 没有未初始化的变量。数值是 `0`，字符串是 `""`，布尔是 `false`，指针、切片、map 等是 `nil`。C# 的局部变量必须先赋值才能读。
- **类型转换必须显式**：`int64(c)`、`float64(a)`。C# 允许 `int` 隐式转 `long`，Go 不允许。
- **整数溢出会回绕**，不抛异常。C# 默认也是回绕；Python 的 `int` 没有上限。
- **常量**在编译期求值，可以保持"无类型"状态参与运算，所以能表达超过 `float64` 精度的值。
- **iota** 是 `const` 块里的行计数器，从 0 开始，用来模拟枚举。

| 类别 | Go 类型 | 说明 | C# 对应 |
|---|---|---|---|
| 布尔 | `bool` | 只有 `true` / `false` | `bool` |
| 有符号整数 | `int` `int8` `int16` `int32` `int64` | `int` 在 64 位平台上是 64 位 | `int` / `long` |
| 无符号整数 | `uint` `uint8` … `uintptr` | `byte` 是 `uint8` 的别名 | `byte` / `ulong` |
| 浮点 | `float32` `float64` | 字面量默认是 `float64` | `float` / `double` |
| 复数 | `complex64` `complex128` | 内置支持 | 无 |
| 字符 | `rune` | `int32` 的别名，一个 Unicode 码点 | `char`（UTF-16 码元） |
| 字符串 | `string` | UTF-8 字节序列，不可变，**不可能是 nil** | `string`（UTF-16） |
| 任意类型 | `any` | `interface{}` 的别名 | `object` |

**C# 枚举与 Go 惯例的对照**：

```go
type Weekday int

const (
	Sunday Weekday = iota // 0
	Monday                // 1
	Tuesday               // 2
)

func (d Weekday) String() string { return weekdayNames[d] } // 实现 fmt.Stringer，打印更友好
```

Go 没有真正的枚举类型：`Weekday(99)` 完全合法，需要自己校验。

### 1.3 函数

示例：[`go/funcs`](go/funcs/main.go)。

```go
// 多返回值：error 约定放在最后一个
func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("divisor is zero")
	}
	return a / b, nil
}
```

- Go 用 `(结果, error)` 代替 C# 的 `TryParse(out ...)` 和异常。
- 命名返回值 `(key, val string, err error)` 常配合 `defer` 做统一处理。
- 可变参数 `func Sum(nums ...int)` 相当于 C# 的 `params`。传切片时加 `...`：`Sum(xs...)`。
- 函数是值：可以赋给变量、作为参数和返回值、写成匿名函数（闭包）。
- **多返回值的调用只能单独使用**，不能和其他参数混在一起：

```go
// fmt.Println(s.Pop(), s.Count())                // 编译错误
top, ok := s.Pop() // 正确：先接住，再使用
fmt.Println(top, ok, s.Count())
```

- **Go 没有函数重载，没有默认参数，没有可选参数**。所以标准库里是 `strconv.Atoi`、`strconv.ParseInt`、`strconv.ParseFloat` 各用一个名字，而不是同一个名字的三种重载。需要"可选配置"时，传一个配置 struct，或使用可变参数。

### 1.4 控制流

示例：[`go/control`](go/control/main.go)。

- 只有 `for` 一种循环关键字，三种形态：`for i := 0; i < n; i++`、`for cond`（相当于 while）、`for {}`（死循环）。
- `range` 遍历切片、数组、map、字符串、channel；Go 1.22 起可以 `range` 整数。
- `if` 和 `switch` 都可以带一条初始化语句：`if n := len(s); n > 0 {`，变量的作用域限于该语句。
- `switch` 默认不穿透，不需要 `break`；`case` 可以是任意表达式；不写表达式的 `switch { case x > 1: }` 相当于 if-else 链。
- 标签可以配合 `break` / `continue` 跳出外层循环。

| | C# | Go |
|---|---|---|
| 循环 | `for`、`foreach`、`while`、`do` | 只有 `for` 和 `range` |
| 遍历集合 | `foreach (var x in xs)` | `for i, x := range xs` |
| 分支穿透 | 不允许，每个 case 必须以 `break` 等语句结束；可用 `goto case` 跳转 | 默认不穿透，显式写 `fallthrough` 才穿透 |
| 模式匹配 switch | `switch expr` 表达式，功能很强 | 很弱，只有值比较和类型 switch |

### 1.5 指针与 nil

- `&x` 取地址，`*p` 解引用。**没有指针运算**。
- `&User{}` 得到指针，最常用。`new(User)` 返回指向零值的指针；Go 1.26 起 `new` 还能直接带初始值：`new(3 + 4)` 得到 `*int`。
- **`nil` 只能赋给六类东西**：指针、切片、map、channel、函数、接口。`int`、`string`、`struct` 不能是 nil。要表达"没有值"，用指针 `*int`，或专门类型如 `sql.NullInt64`。
- 不需要考虑内存分配在栈还是堆，编译器通过"逃逸分析"决定，由垃圾回收器管理。

| | C# | Go | Python |
|---|---|---|---|
| 引用类型变量 | `class` 的变量本身就是引用 | 需要显式用指针 `*T` | 名字本身就绑定到对象 |
| 传引用 | `ref` / `out` | 传指针 `*T` | 可变对象天然"传引用" |
| 空值 | `null`、可空值类型 `int?` | `nil`，值类型没有 null | `None` |

### 1.6 struct 与方法

示例：[`go/structs`](go/structs/main.go)。

```go
type User struct {
	ID    int
	Name  string
	email string // 小写：包内可见
}

// 值接收者：拿到副本，不能修改原对象
func (u User) DisplayName() string { return u.Name }

// 指针接收者：可以修改原对象
func (u *User) Rename(name string) { u.Name = name }
```

**值接收者还是指针接收者**，按顺序判断：

1. 方法需要修改接收者，用指针。
2. 结构体很大，拷贝代价高，用指针。
3. 结构体是小而不可变的值（如 `time.Duration`、坐标），用值。
4. 结构体含 `sync.Mutex` 等不能拷贝的字段，必须用指针。
5. 同一个类型的所有方法尽量统一；只要有一个用了指针，其余也用指针。

其他要点：

- **方法集**影响接口实现：`User` 类型只有值接收者方法，`*User` 同时有值接收者和指针接收者方法。详见阶段 2。
- **nil 接收者是合法的**：可以对一个 nil 的 `*User` 调用方法，方法里判断 `if u == nil`。
- struct 的所有字段都可比较时，可以直接 `==` 比较。
- 没有 `this`，接收者的名字自己起，惯例是用类型的首字母。
- **没有构造函数、析构函数、属性语法**。惯例是写 `NewXxx()` 函数；字段直接暴露，只有需要逻辑时才写方法。
- **嵌入**是组合，不是继承：

```go
type Admin struct {
	User // 匿名嵌入：Admin 获得 User 的字段和方法
	Role string
}
```

| | C# | Go | Python |
|---|---|---|---|
| 定义类型 | `class`、`record`、`struct` | 只有 `struct` | `class` |
| 构造 | 构造函数 | `NewXxx()` 函数 | `__init__` |
| 私有字段 | `private` | 小写字段 | 约定 `_name` |
| 属性 | `prop { get; set; }` | 公开字段，或手写方法 | `@property` |
| 值相等的类型 | `record` | 字段可比较的 struct | `@dataclass` |
| 复用代码 | 继承 | 嵌入（组合） | 多继承、混入 |

### 1.7 接口入门

示例：[`go/interfaces`](go/interfaces/main.go)。

- 接口是一组方法签名。**类型不需要声明实现某个接口，只要方法集包含接口的全部方法就算实现**，这叫隐式实现或结构化类型。
- 因此可以给已有的类型（包括标准库类型）事后定义接口，不用修改它的代码。
- 惯例是**在使用方定义接口，并且越小越好**。标准库里最重要的接口都只有一两个方法：`error`、`io.Reader`、`io.Writer`、`fmt.Stringer`。
- `any` 是 `interface{}` 的别名，能装任何值，取出来用类型断言。
- 类型断言 `v.(Rect)` 返回 `(值, 是否成功)`，相当于 C# 的 `is` 模式匹配。
- 类型 switch `switch v := s.(type)` 相当于按类型做模式匹配。

```csharp
// C#
public interface IShape { double Area(); }
public record struct Rect(double W, double H) : IShape   // 必须显式写出 : IShape
{
    public double Area() => W * H;
}
```

```go
// Go
type Shape interface{ Area() float64 }

type Rect struct{ W, H float64 }

func (r Rect) Area() float64 { return r.W * r.H } // Rect 不知道 Shape 的存在
```

```python
# Python：Protocol 同样是隐式的
class Shape(Protocol):
    def area(self) -> float: ...


@dataclass
class Rect:
    w: float
    h: float

    def area(self) -> float:
        return self.w * self.h
```

C# 的接口通常由提供方定义，并且常被用来做"多态抽象"。照搬这个习惯写 Go，会得到大量只有一个实现的接口。记住 Go 的谚语：**接口越大，抽象越弱**。

### 1.8 泛型入门

示例：[`go/generics`](go/generics/main.go)。

```go
func Max[T cmp.Ordered](a, b T) T { // 约束 T 必须支持 < 和 >
	if a > b {
		return a
	}
	return b
}

type Stack[T any] struct{ items []T } // 泛型类型

// Go 1.27 起：方法可以有自己的类型参数
func (s *Stack[T]) Map[U any](f func(T) U) []U { /* ... */ }
```

- 类型参数写在函数名或类型名后的方括号里。
- 约束是接口，可以是 `any`、`comparable`、`cmp.Ordered`，也可以是自定义的类型集合：`~int | ~float64`，`~T` 表示"底层类型是 T 的所有类型"。
- **约束不能是具体类型**，例如不能写 `[T int]`，要写 `[T ~int]`。
- 调用时通常能自动推断类型参数；推不出来时要显式写，例如 `slices.Clone[int](nil)`。
- **Go 1.27 起，方法可以声明类型参数**，旧教程里"方法不能有类型参数"的说法已过时。限制仍然存在：接口里的方法不能带类型参数，泛型方法也不能用来实现接口。
- **什么时候用泛型**：写与元素类型无关的数据结构和工具函数。不要用泛型模拟继承或多态，那是接口的工作。

| | C# | Go | Python |
|---|---|---|---|
| 泛型函数 | `T Max<T>(T a, T b)` | `Max[T cmp.Ordered](a, b T) T` | `def max[T](a: T, b: T) -> T`（3.12 起） |
| 约束 | `where T : IComparable<T>` | 接口，可用类型集合 | 无强制约束 |
| 协变与逆变 | `out` / `in` | 没有 | 无 |
| 运行时信息 | 有完整的泛型类型信息 | 按"类型形状"生成代码，运行时保留的类型信息有限 | 注解，运行时不检查 |

---

## 第二部分：Python 对照

目标：用大约 5 小时，达到能读写普通 Python 脚本的水平。示例：[`s01_basics.py`](py/s01_basics.py)、[`s01_classes.py`](py/s01_classes.py)。

### P1.1 运行模型

- 解释执行。`.py` 文件就是模块，顶层代码在**被导入时也会执行**，所以运行逻辑要放在 `if __name__ == "__main__":` 里。
- 缩进表示代码块，不用大括号，不需要分号。
- 没有 `main` 函数，也没有包声明。目录里有 `__init__.py`（或按命名空间包规则）就算一个包。
- **虚拟环境**是必需的：每个项目独立的依赖目录。本仓库用 uv 管理，`.venv` 在仓库根目录，`uv run` 会自动使用它。
- 类型注解只是给 IDE 和 mypy 看的，解释器不强制。所以校验外部输入必须用 Pydantic（阶段 2、阶段 5）。

### P1.2 变量与类型

- 没有声明语句，赋值即定义。变量名是绑定到对象上的标签。
- `int` 没有上限，`float` 是双精度，`bool` 是 `int` 的子类（`True == 1`），`None` 相当于 null 但它是一个真实的对象。
- 判空写 `x is None`，不写 `x == None`。
- 字符串不可变，是 Unicode 码点序列。`len("中文")` 是 2，而 Go 的 `len("中文")` 是 6（UTF-8 字节数）。

### P1.3 集合

| Python | C# | Go | 备注 |
|---|---|---|---|
| `list` | `List<T>` | slice | 可变，可混合类型 |
| `dict` | `Dictionary<K,V>` | map | key 必须可哈希 |
| `tuple` | 值元组 | 没有直接对应，用 struct 或多返回值 | 不可变 |
| `set` | `HashSet<T>` | 没有内置，用 `map[T]struct{}` | |
| 推导式 | LINQ | 循环 | `[f(x) for x in xs if cond]` |

- **切片** `xs[1:4]`、`xs[::2]`、`xs[-2:]`。语法像 Go，但 Python 得到的是新列表，Go 得到的是共享底层数组的视图。
- 并行遍历用 `zip(a, b)`，建议显式写 `strict=`，ruff 也会检查这一项。

### P1.4 控制流

- `if` / `elif` / `else`；`for x in xs`（没有经典 `for(;;)`，用 `range(n)`）；`while`。
- `match` / `case`（3.10 起）相当于 C# 的 switch 表达式，可以解构：`case (0, 0):`。

### P1.5 函数

- 默认参数、关键字参数（调用时顺序无关）、`*args`、`**kwargs`。
- **可变默认参数陷阱**：`def f(xs=[])` 的默认列表在多次调用之间共享。应该写 `xs=None` 再在函数内创建。
- `lambda` 是单行匿名函数；装饰器 `@xxx` 相当于"接收函数并返回函数"的高阶函数，用途类似 AOP 和特性，但在运行时执行。
- `yield` 生成器相当于 C# 的 `yield return`，惰性求值。

### P1.6 类

- `__init__` 是构造函数，`self` 相当于 `this`，必须显式写成第一个参数。
- 实例属性可以随时动态添加，不需要先声明。
- `@property` 定义只读属性。双下划线方法（如 `__repr__`、`__eq__`、`__len__`）用于定制内置行为，相当于运算符重写。
- `@dataclass` 自动生成 `__init__`、`__repr__`、`__eq__`，相当于 C# 的 `record`。
- `Protocol` 是隐式的结构化类型，对应 Go 的接口；`ABC` 是需要显式继承的抽象基类，对应 C# 的接口。
- Python 有继承和多继承，通过 MRO 决定方法查找顺序，`super()` 用于调用父类。

### P1.7 异常初识

- `try` / `except 类型 as e` / `else` / `finally`；`raise` 抛出；`raise 新异常 from 原异常` 保留因果链，相当于 Go 的 `%w`。
- Python 的风格是 EAFP："先做，出错再处理"，例如 `try: d[k] except KeyError:`。Go 的风格是先检查：`v, ok := m[k]`。

---

## 练习

每项都做到"能运行、`go vet` 通过、`gofmt -l` 无输出"。Python 部分要求 `uv run ruff check` 无报错。

### Go

| 编号 | 任务 | 验收标准 |
|---|---|---|
| ex01 | `go/ex01-fizzbuzz/main.go`：打印 1 到 100，3 的倍数打印 Fizz，5 的倍数打印 Buzz，15 的倍数打印 FizzBuzz | 输出正确；只用 `for` 和 `if` / `switch` |
| ex02 | `go/ex02-calc/main.go`：命令行四则运算计算器，参数为 `数 运算符 数` | 除零返回 error 而不是 panic；非法运算符返回 error；写出两种错误的具体信息 |
| ex03 | `go/ex03-minmax/`：泛型函数 `Min`、`Max` 和测试文件 | 支持 `int`、`float64`、`string`；表驱动测试至少 6 组用例，含相等的情况 |
| ex04 | `go/ex04-shapes/`：`Shape` 接口和 `Rect`、`Circle`、`Triangle` | 实现 `TotalArea`；用 `slices.SortFunc` 按面积排序；为 `Triangle` 写一个"非法边长返回 error"的构造函数 |
| ex05 | `go/ex05-wordcount/main.go`：统计一段文本里每个单词的出现次数 | 用 map 实现；结果按出现次数降序打印（提示：把 map 转成切片后 `slices.SortFunc`） |
| ex06 | `go/ex06-stack/`：泛型栈 `Stack[T]`，带 `Push`、`Pop`、`Len` | `Pop` 空栈返回 `(零值, false)`；写测试；再写一个方法 `Map`（练习 Go 1.27 的泛型方法） |

### Python

| 编号 | 任务 | 验收标准 |
|---|---|---|
| py01 | `py/s01_fizzbuzz.py` + 测试 | 用推导式和 `match` 各实现一遍；测试至少 4 个边界值 |
| py02 | `py/s01_linq.py`：把 5 条 LINQ 写法翻译成推导式 | 筛选、投影、字典化、分组（`collections.defaultdict`）、求和 |
| py03 | `py/s01_models.py`：定义 `@dataclass(frozen=True)` 的 `Point` 和 `Protocol` 的 `Shape` | 用 `mypy` 检查通过：`uv run mypy stage01-basics/py/s01_models.py` |
| py04 | `py/s01_textwrap.py`：实现 Go 的 `strings.Fields` 和 `strings.SplitN` | 带 pytest 测试；体会 Python 的 `str.split()` 与 Go 的差异 |

额外练习：`E:\Go\go-learning-demo` 的 ch01、ch03、ch04。

---

## 自测

先不看资料回答，再对照下面的小结。

1. Go 里"未使用的局部变量"是警告还是错误？
2. `int`、`string`、`struct` 可以是 `nil` 吗？要表达"可能没有的整数"怎么写？
3. 为什么下面这行不能编译？`fmt.Println(s.Pop(), n)`，其中 `Pop` 返回 `(T, bool)`。
4. Go 没有函数重载，标准库怎么表达"解析整数"和"解析浮点数"？
5. `Rect` 只实现了指针接收者的 `Area()`，`var s Shape = Rect{}` 能编译吗？
6. 接口应该定义在实现方还是使用方？为什么？
7. 泛型约束能写 `[T int]` 吗？正确的写法是什么？
8. Go 1.27 的泛型方法有哪些限制？
9. Python 中 `len("中文")` 和 Go 中 `len("中文")` 的值分别是多少？
10. Python 中 `def f(xs=[])` 有什么问题？
11. Python 的 `Protocol` 和 `ABC` 的区别是什么？各对应 C# / Go 的什么概念？

<details>
<summary>参考答案</summary>

1. 编译错误。未使用的 import 同样是错误。
2. 不可以。用指针 `*int`，或 `sql.NullInt64` 这样的专门类型。
3. 多返回值的调用只能单独使用，要先赋给变量。
4. 用不同的函数名：`strconv.Atoi`、`strconv.ParseInt`、`strconv.ParseFloat`。
5. 不能。`Rect` 的方法集里只有值接收者的方法，`*Rect` 才包含指针接收者的方法。应该写 `&Rect{}`，或者把 `Area` 改成值接收者。
6. 使用方。这样实现方不需要依赖接口，接口也可以保持最小。
7. 不能。约束必须是接口，写成 `[T ~int]`。
8. 接口里的方法不能带类型参数；泛型方法不能用来实现接口。
9. Python 是 2（码点数），Go 是 6（UTF-8 字节数）。
10. 默认值只在函数定义时创建一次，多次调用会共享同一个列表。应改为默认 `None`，在函数内创建。
11. `Protocol` 是隐式的结构化类型，对应 Go 的接口；`ABC` 需要显式继承，对应 C# 的接口。

</details>

## 延伸阅读

- [A Tour of Go](https://go.dev/tour/)：Methods and interfaces、Generics 两节。
- [Go by Example](https://gobyexample.com/)：Values、Variables、Constants、For、If/Else、Switch、Functions、Multiple Return Values、Variadic Functions、Closures、Structs、Methods、Interfaces、Generics。
- [Effective Go](https://go.dev/doc/effective_go)：Formatting、Commentary、Names、Control structures、Functions and data。
- [Python 官方教程（中文）](https://docs.python.org/zh-cn/3.12/tutorial/)：第 3 至 9 章，重点是数据结构、模块、输入输出和输出、错误和异常、类。
- 下一阶段：[阶段 2 核心类型与惯用法](../stage02-types/README.md)。

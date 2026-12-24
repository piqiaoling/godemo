# 阶段 9：进阶

> 不设固定时长，可以当作参考手册：前面的阶段遇到相关问题时回来查对应的节。
> 代码写在 [`go/`](go/) 和 [`py/`](py/)。

这一章回答三类问题：Go 在底层是怎么工作的；怎样把 Go 程序写对、写快；有 C# 背景的人最容易在哪里犯错。

---

## 第一部分：Go

### 9.1 内存与垃圾回收

**值放在哪里**由编译器决定，不需要你操心，但理解它有助于写出少分配的代码：

- 局部变量通常在**栈**上，函数返回时自动回收，几乎没有成本。
- 变量的地址逃出了函数（被返回、存进了堆上的结构、被闭包捕获）时，它被分配到**堆**上，由垃圾回收器回收。
- 判断过程叫**逃逸分析**，可以用下面的命令查看每个变量的决定和原因：

```bash
go build -gcflags="-m" ./目录 2>&1 | grep -E "escapes to heap|moved to heap"
```

常见的逃逸原因：返回局部变量的指针；赋值给 `interface{}` 参数；闭包捕获了会被修改的变量；在编译期无法确定大小的切片或 map；向 channel 发送指针。

**内存对齐**：结构体的字段按对齐要求排列，字段顺序不同，占用的内存可能不同。`unsafe.Sizeof` 和 `unsafe.Alignof` 可以查看。

**垃圾回收器**：

- Go 使用并发的**标记清除**算法，采用三色抽象和写屏障，大部分标记工作与程序同时进行，停顿很短。
- **`GOGC`** 控制堆增长的百分比，默认 100，即堆翻倍时触发回收。**`GOMEMLIMIT`**（Go 1.19 起）设置内存上限，两者配合使用。
- Go 1.26 起，默认的垃圾回收器换成了 **Green Tea**，对大量小对象的局部性更好。
- **对照**：.NET 使用分代回收，利用"对象大多早死"的假设；Python 以引用计数为主，处理循环引用时才运行分代回收。

### 9.2 调度器：GMP 模型

| 概念 | 含义 |
|---|---|
| G | goroutine，包含执行的代码和栈 |
| M | 操作系统线程，真正执行代码的实体 |
| P | 处理器，持有运行队列，必须绑定一个 M 才能运行 G。数量由 `GOMAXPROCS` 决定，默认等于 CPU 核数 |

工作方式：

- 每个 P 有一个**本地运行队列**，新建的 goroutine 优先放入本地队列；本地队列满了放进**全局队列**。
- P 的本地队列空了，会尝试从全局队列或其他 P 的队列里**窃取**一半的任务（work stealing）。
- goroutine 发起**系统调用**而阻塞时，M 会与 P 分离，P 被交给别的线程继续运行其他 goroutine，所以系统调用不会拖住整个线程池。
- **抢占**：早期的 Go 只能在函数调用处切换 goroutine。Go 1.14 起支持基于信号的异步抢占，一个没有函数调用的死循环也不会饿死别人。
- **`GOMAXPROCS`**：Go 1.25 起会感知容器的 CPU 限额，不需要在容器里手动设置。

**对照**：.NET 的线程池专注于"用少量线程服务大量短任务"；Go 的调度器专注于"让海量 goroutine 都能便宜地存在并随时切换"。

### 9.3 性能剖析与优化

**先测量，再优化**。Go 自带完整的剖析工具。

**pprof** 能采集的数据：

| 类型 | 回答的问题 |
|---|---|
| cpu | CPU 时间花在哪些函数上 |
| heap | 谁在分配内存，堆里有什么 |
| goroutine | 有多少 goroutine，都停在哪里 |
| block | goroutine 在阻塞同步上花了多久 |
| mutex | 锁竞争的情况 |
| goroutineleak | 哪些 goroutine 泄漏了（Go 1.27 起） |

三种采集方式：

```go
import _ "net/http/pprof" // 空白导入：把 /debug/pprof 下的各个端点注册到默认的 ServeMux

// 在 main 里单独起一个端口，只让本机或容器网络内能访问
go func() {
	log.Println(http.ListenAndServe("localhost:6060", nil))
}()
```

```bash
# 2. 基准测试时采集
go test -bench=. -cpuprofile=cpu.out -memprofile=mem.out ./目录

# 3. 用 go tool pprof 分析
go tool pprof -http=:8080 cpu.out   # 浏览器里看，Go 1.26 起默认显示火焰图
go tool pprof cpu.out               # 交互模式，常用命令：top、list 函数名、web
```

**执行追踪**（trace）展示调度、垃圾回收、系统调用的完整时间线，适合排查延迟问题：

```bash
go test -trace=trace.out ./目录
go tool trace trace.out
```

**基准测试**的规范写法：

```go
var sink int // 包级变量，防止编译器把结果优化掉

func BenchmarkSum(b *testing.B) {
	nums := make([]int, 1000)
	b.ReportAllocs() // 报告每次操作的内存分配次数
	for b.Loop() {
		sink = sum(nums)
	}
}
```

比较优化前后的结果要用 **benchstat**，它会对多次运行做统计检验：

```bash
go test -bench=. -benchmem -count=10 > old.txt
# 修改代码
go test -bench=. -benchmem -count=10 > new.txt
go run golang.org/x/perf/cmd/benchstat@latest old.txt new.txt
```

**优化的优先级**，从收益最大到最小：

1. **算法和数据结构**，以及 SQL 的执行计划。绝大多数性能问题在这里。
2. **减少分配**：用 `make` 预分配切片和 map 的容量；用 `strings.Builder`；用 `sync.Pool` 复用临时对象；避免不必要的接口装箱。
3. **减少拷贝**：用 `io.Copy` 流式处理；大结构体用指针传递。
4. **批处理与并发**：合并数据库请求；用 errgroup 并行独立的调用。
5. **编译器优化**：让小函数被内联（用 `-gcflags="-m"` 查看是否内联）；基于配置文件的优化（PGO），在构建时加 `-pgo=auto`。

### 9.4 反射与 unsafe

**反射的三条定律**（来自 Rob Pike 的博客文章）：

1. 反射从接口值得到反射对象。
2. 反射可以从反射对象还原出接口值。
3. 要修改反射对象，它对应的值必须是可以设置的。

```go
t := reflect.TypeOf(42)        // reflect.Type：类型信息
v := reflect.ValueOf(42)       // reflect.Value：值信息
v.Kind()                       // Int、String、Struct、Slice 等
v.Type().Field(i).Tag.Get("json") // 读取 struct tag
```

- 反射比直接访问慢一到两个数量级，只在框架和通用库里使用：`encoding/json`、`text/template`、ORM、依赖注入工具都建立在它之上。
- 应用代码里需要反射时，先想想能不能用接口或代码生成代替。

**unsafe** 绕过类型系统，规则只有一条：**`unsafe.Pointer` 必须指向有效的内存**。

- 标准库提供的两个相对安全的工具，用于 `string` 和 `[]byte` 之间的**零拷贝**转换：`unsafe.String(ptr, len)` 和 `unsafe.Slice(ptr, len)`（Go 1.20 起）。普通的 `string(b)` 和 `[]byte(s)` 都会发生拷贝。
- 零拷贝的前提是之后不修改底层的字节，否则会引入很难排查的错误。
- **cgo** 用于调用 C 库。每次调用有线程和栈的切换成本；启用 cgo 后交叉编译也会变复杂。能用纯 Go 的库就不要用 cgo。本机装有 MSYS2 的 gcc，可以跑通一个调用 C 函数的小例子，体会它的写法和成本。

### 9.5 泛型与迭代器深入

- **实现方式**：Go 按类型的"形状"生成代码，而不是为每个具体类型都生成一份，所以编译出来的二进制不会膨胀，运行速度接近手写的具体类型代码。
- **迭代器的两种风格**：**推**模式是 `iter.Seq`，生产者调用 `yield` 把值推给消费者，可以直接用 `for range`；**拉**模式是 `iter.Pull`，消费者主动调用 `next()` 取下一个值。
- **带错误的迭代**：约定写成 `iter.Seq2[T, error]`，`range` 的时候同时拿到值和错误。
- **限制**：接口里的方法不能有类型参数；泛型方法不能用来实现接口。
- 什么时候**不要**用泛型：`any` 就够的时候；只需要一个方法的抽象时（用函数类型）；想模拟继承和多态时（用接口）。

### 9.6 常见坑清单

**Go 的坑**，每一条都值得亲手写一个最小示例复现：

| 编号 | 坑 | 说明与对策 |
|---|---|---|
| 1 | nil 接口 | 具体类型的 nil 指针放进接口后，接口不等于 nil |
| 2 | 切片共享底层数组 | 子切片会修改原数据；需要独立时用 `slices.Clone` |
| 3 | `append` 的结果 | 必须赋回原变量，可能换了底层数组 |
| 4 | map 并发写 | 致命错误，无法恢复。加锁或用 channel |
| 5 | `defer` 写在循环里 | 推迟到函数结束才执行。把循环体抽成函数 |
| 6 | goroutine 泄漏 | 每个 goroutine 都要有退出条件 |
| 7 | 变量遮蔽 | `if err := f(); err != nil` 里的 `err` 是新变量，注意别把外层的 `err` 弄丢 |
| 8 | 拷贝锁 | 含 `Mutex` 的结构体用指针传递，`go vet` 能查出 |
| 9 | 字符串的 `len` | 是字节数，不是字符数 |
| 10 | 数字进 `map[string]any` | 默认变成 `float64`，大整数会丢精度 |
| 11 | 时间的比较 | 用 `Equal` 或 `Compare`，不要用 `==`；存储用 UTC |
| 12 | `for range` 得到的是副本 | 要修改元素就用下标 |
| 13 | `http.Client` 没设超时 | 请求可能永久挂起 |
| 14 | 响应体没有关闭或读完 | 连接无法复用，`defer resp.Body.Close()` |
| 15 | 多次关闭 channel | 会 panic。由发送方关闭，只关一次 |
| 16 | 向 nil map 写入 | 会 panic。先 `make` |
| 17 | 结构体里有切片字段 | 不能用 `==` 比较，用 `reflect.DeepEqual` 或自己写比较函数 |
| 18 | 用 `==` 比较错误 | 应该用 `errors.Is`，否则包装后的错误匹配不上 |
| 19 | 指针接收者与接口 | 只有指针接收者方法的类型，必须用指针来满足接口 |
| 20 | struct tag 拼写错误 | 静默失效，没有任何提示 |

**从 C# 转过来的人容易犯的错**：

| 习惯 | 在 Go 里的对应做法 |
|---|---|
| 找继承、抽象类、构造函数 | 嵌入加 `NewXxx` 函数 |
| 想抛异常 | 返回 `error`，`panic` 只用于程序缺陷 |
| 先定义接口再写实现，到处是只有一个实现的接口 | 在使用方定义小接口，先写具体类型 |
| 用重载和默认参数 | 不同的函数名、可变参数、配置 struct |
| 期待 LINQ | 循环，以及 `slices`、`maps` 包 |
| 期待和 C# 一样强的泛型 | 用接口解决多态，泛型只做类型无关的工具 |
| 期待属性、注解 | 公开字段或方法；struct tag |
| 用 `Task.Run` 的思路起 goroutine，然后不等它 | 每个 goroutine 都要有等待和退出的安排 |
| 找内置的依赖注入容器 | 手写构造函数注入 |
| 在值类型上定义方法，期待"虚方法"分派 | 需要多态时定义接口 |

### 9.7 设计模式在 Go 中的形态

Go 没有继承，所以设计模式的样子和 C# 很不一样，多数时候更简单。

| 模式 | C# 的常见写法 | Go 的写法 |
|---|---|---|
| 创建对象 | 构造函数 | `NewXxx` 函数 |
| 可选的创建参数 | 可选参数、Builder | 函数式选项 |
| 单例 | DI 容器里的单例 | 包级变量，必要时用 `sync.Once` |
| 策略 | 接口加多个实现类 | 函数类型，或只有一个方法的小接口 |
| 观察者、事件 | `event`、消息总线 | channel 或回调函数 |
| 装饰器、AOP | 特性加拦截器 | 中间件：函数包装函数 |
| 迭代器 | `IEnumerable`、`yield return` | `iter.Seq`，`range` 遍历函数 |
| 适配器 | 类适配器 | 隐式满足接口，例如 `http.HandlerFunc` 适配 `http.Handler` |
| 工厂 | 工厂方法 | `map[string]构造函数` |
| 模板方法 | 抽象类 | 把变化的步骤作为函数参数传入 |
| 依赖注入 | 容器 | 构造函数注入，或 wire |

**函数式选项**（functional options）是 Go 里表达"可选配置"的标准方式，用来代替默认参数：

```go
type Option func(*Server)

func WithTimeout(d time.Duration) Option {
	return func(s *Server) { s.timeout = d }
}

func NewServer(addr string, opts ...Option) *Server {
	s := &Server{addr: addr, timeout: 30 * time.Second} // 默认值
	for _, opt := range opts {
		opt(s)
	}
	return s
}
```

**中间件**是最能体现 Go 风格的模式：`func(http.Handler) http.Handler`。一个函数签名就实现了装饰器、责任链、AOP 三种模式。

### 9.8 代码风格与评审

- **先读两份官方文档**：[Effective Go](https://go.dev/doc/effective_go) 和 [Code Review Comments](https://go.dev/wiki/CodeReviewComments)。它们是社区评审的共同标准。
- **包设计**：
  - 包名用单个名词，如 `http`、`sql`、`parser`。不要建 `util`、`common`、`helper` 这样的包。
  - 在包注释里用一句话说明这个包提供什么。
  - 导出的标识符都要有注释，以标识符的名字开头。
  - **接受接口，返回结构体**：参数用接口让调用方灵活，返回值用具体类型让调用方能用到全部方法。
  - **零值可用**：类型用零值初始化后就应该能工作，例如 `bytes.Buffer`、`sync.Mutex`。
  - 尽量不要写 `init` 函数，把初始化放进显式调用的函数。
- **API 的兼容性**：导出的函数和类型一旦发布就不要改签名，新增而不是修改。需要调整时先标记为弃用，写清楚替代方案。
- **项目布局**：不要机械地套用网上的目录模板。官方的态度是"按需组织"，小项目几个文件就够。

---

## 第二部分：Python

### 9.9 CPython 的内部

- **一切皆对象**：整数、函数、类都是堆上的 `PyObject`，都带引用计数和类型指针。
- **内存管理**：以**引用计数**为主，引用归零立即回收；**分代垃圾回收**只负责解决循环引用。
- **GIL**：每个进程一把的全局锁，保证同一时刻只有一个线程执行字节码。解释器会定期检查是否要切换线程（间隔由 `sys.getswitchinterval()` 给出）。做 IO 或调用释放了 GIL 的 C 扩展时，其他线程可以运行。
- **`__slots__`**：给类定义后，实例不再有 `__dict__`，省内存，访问更快。
- **性能演进**：3.11 和 3.12 的解释器明显提速；3.13 加入实验性的即时编译。

**对照**：Go 和 .NET 都有真正的多线程并行和成熟的即时编译或提前编译，Python 用简单的实现换来了灵活性，代价是速度。

### 9.10 性能剖析与加速

```bash
python -m cProfile -s cumtime main.py    # 确定性剖析：统计每个函数的调用次数和耗时
python -m timeit "表达式"                 # 微基准
py-spy top --pid 进程号                   # 采样剖析，可以挂到正在运行的进程上，不需要改代码
```

- **`tracemalloc`** 可以定位内存的来源。
- **加速的优先级**：
  1. 换算法，减少重复计算。
  2. 用内置类型和 C 扩展：NumPy 的向量化运算比 Python 循环快几十到几百倍；`functools.cache` 做记忆化。
  3. CPU 密集的任务交给多进程。
  4. 把热点代码用 Rust 或 C 重写成扩展（工具：PyO3、maturin、Cython），或者整体交给 Go 服务。

### 9.11 类型系统深入

| 工具 | 用途 |
|---|---|
| `TypeVar`、泛型函数 `def f[T](x: T) -> T` | 泛型 |
| `ParamSpec` | 泛型化函数的参数，用于装饰器的类型标注 |
| `Protocol` | 结构化类型，隐式接口 |
| `TypedDict` | 字典的字段类型 |
| `overload` | 按参数类型区分返回值的重载 |
| `TypeIs` | 类型收窄（3.13 起进入标准库，3.12 可从 `typing_extensions` 导入） |

类型注解不会被解释器检查，**用 mypy 的严格模式检查才有价值**。在 `pyproject.toml` 里配置 `[tool.mypy] strict = true`，然后 `uv run mypy app`。

### 9.12 元编程

- **描述符**是属性访问的底层机制：`@property`、类方法、`__slots__` 都靠它实现。
- **`__getattr__`、`__getattribute__`** 可以拦截属性的读取，ORM 的延迟加载就是这样实现的。
- **`__init_subclass__`** 在定义子类时触发，适合做注册和校验，比元类更常用。
- **元类**能控制类的创建，功能强大但很少需要。
- **`inspect`** 模块可以查看对象的结构，用途相当于 Go 的 `reflect`。

### 9.13 打包与发布

`pyproject.toml` 描述包的元数据、依赖和构建方式。`uv build` 生成 wheel 文件，`uv publish` 发布到 PyPI。命令行工具的入口点配置在 `[project.scripts]` 里。给自己的项目建包时用 `uv init --package`。

---

## 练习

从下面挑感兴趣的做，重点是亲手复现坑、亲手测量性能。

### Go

| 编号 | 任务 | 验收标准 |
|---|---|---|
| ex01 | `ex01-escape/`：写 5 个会逃逸和 5 个不逃逸的函数，用 `-gcflags="-m -l"` 查看并解释 | 每个结论都有编译器输出的依据 |
| ex02 | `ex02-bench/`：给一个字符串拼接的函数写基准，用 `strings.Builder` 优化前后对比 | 用 benchstat 出对比报告，注明分配次数的变化 |
| ex03 | `ex03-pprof/`：写一个有性能问题的 HTTP 服务，用 pprof 找出热点并修复 | 记录修复前后的 cpu profile 截图或 top 列表 |
| ex04 | `ex04-pitfalls/`：把 9.6 的 20 个坑每个写成一个失败示例和修复后的版本 | 每个示例放在单独的测试函数里，注释说明原因 |
| ex05 | `ex05-patterns/`：实现函数式选项、中间件、用 channel 做的发布订阅 | 都有测试 |
| ex06 | `ex06-leak/`：给一个服务加 goroutine 泄漏检测（goleak 或 goroutineleak profile） | 能检测出一个故意写的泄漏 |

### Python

| 编号 | 任务 | 验收标准 |
|---|---|---|
| py01 | `py/s09_profile/`：用 cProfile 和 py-spy 分析一个慢脚本并优化 | 记录优化前后的耗时；至少用一次 NumPy 向量化对比 |
| py02 | `py/s09_typing/`：给阶段 8 的 Python 项目加上完整的类型注解 | `uv run mypy --strict app` 通过 |
| py03 | `py/s09_pitfalls/`：Python 常见坑各写一个示例：可变默认参数、迟绑定闭包、`is` 与 `==`、浅拷贝、裸 `except` | 每个示例配一个测试 |
| py04 | 可选：用 PyO3 或 Cython 写一个简单的扩展，与纯 Python 对比性能 | 有基准对比数据 |

---

## 自测

1. 什么是逃逸分析？列出三个导致变量逃逸到堆上的原因。
2. `GOGC` 和 `GOMEMLIMIT` 各控制什么？
3. GMP 模型里，goroutine 发起阻塞的系统调用时，P 会怎样？
4. `GOMAXPROCS` 默认是多少？Go 1.25 之后在容器里有什么变化？
5. 想知道"goroutine 都阻塞在哪里"，应该采集哪种 profile？
6. 基准测试里为什么要把结果赋给一个包级变量？
7. 优化 Go 程序时，优先级最高的手段是什么？
8. 反射的三条定律是什么？
9. `unsafe.String` 与 `string(b)` 的区别和风险？
10. Go 里如何表达"可选的构造参数"？
11. "接受接口，返回结构体"的理由是什么？
12. Python 的内存管理以什么为主？GIL 保证了什么？
13. Python 的 CPU 密集任务有哪些加速手段？
14. Python 的类型注解在运行时会被检查吗？

<details>
<summary>参考答案</summary>

1. 编译器分析变量的作用域，决定它分配在栈上还是堆上。返回局部变量的指针、赋值给接口、被闭包捕获并修改、大小在编译期未知，都会导致逃逸。
2. `GOGC` 控制堆增长多少时触发回收；`GOMEMLIMIT` 设置内存的软上限。
3. M 与 P 分离，P 被交给另一个线程继续运行其他 goroutine。
4. 默认等于 CPU 核数。Go 1.25 起会读取容器的 CPU 限额，不需要手动设置。
5. goroutine profile。
6. 防止编译器认为结果没有用到而把被测代码优化掉。
7. 改进算法和数据结构，以及优化 SQL。
8. 从接口值得到反射对象；从反射对象还原接口值；修改反射对象的前提是值可设置。
9. `unsafe.String` 不拷贝底层字节，`string(b)` 会拷贝。风险是之后修改底层的字节会导致字符串的内容变化，违反字符串不可变的约定。
10. 函数式选项：接收 `...Option`，每个 `Option` 是修改配置的函数。
11. 参数用接口让调用方可以传入任何满足要求的实现；返回具体类型让调用方可以使用该类型的所有方法，也避免多余的抽象。
12. 以引用计数为主，分代回收处理循环引用。GIL 保证同一时刻只有一个线程在执行字节码。
13. 用内置类型和 C 扩展（如 NumPy）、记忆化、多进程，以及用 Rust 或 C 重写热点。
14. 不会。注解只供 IDE 和 mypy 这类工具使用。

</details>

## 延伸阅读

- [Effective Go](https://go.dev/doc/effective_go)、[Code Review Comments](https://go.dev/wiki/CodeReviewComments)：再读一遍，会有新的理解。
- [100 Go Mistakes](https://github.com/teivah/100-go-mistakes)：9.6 的展开版，值得通读。
- [Go 101](https://go101.org/)：对语言细节的讲解很深入。
- [Google Go 风格指南](https://google.github.io/styleguide/go/)：三部分，Decisions 和 Best practices 尤其值得读。
- [Go 官方博客的 "The Laws of Reflection"](https://go.dev/blog/laws-of-reflection)。
- [Go 官方博客的 "Profiling Go Programs"](https://go.dev/blog/pprof) 和 [Go 诊断文档](https://go.dev/doc/diagnostics)。
- [Go 官方博客的 "Getting to Go: The Journey of Go's Garbage Collector"](https://go.dev/blog/ismmkeynote)。
- [Go 内存模型](https://go.dev/ref/mem)。
- 书：《The Go Programming Language》（Go 语言圣经），讲调度器和内存的章节可以配合搜索"Go GMP 模型""Go 语言设计与实现"来读。
- Python：[官方文档的 profile 模块（cProfile）](https://docs.python.org/zh-cn/3.12/library/profile.html)、[typing 模块](https://docs.python.org/zh-cn/3.12/library/typing.html)。书：《Fluent Python》（流畅的 Python）、《High Performance Python》。
- 回到 [学习计划](../docs/00-学习计划.md)，回顾里程碑是否全部完成。

# 阶段 2：核心类型与惯用法

> 预计 4 天，每天约 3 小时。代码写在 [`go/`](go/) 和 [`py/`](py/)。
> 这是"思维差异"最密集的阶段，也是里程碑 M1 的所在。

## 学完能做到

- 解释并避开切片共享底层数组、`append` 扩容、nil 接口的坑。
- 设计带类型的错误体系，正确使用 `errors.Is` / `errors.As` / `errors.AsType`。
- 用 struct tag 完成 JSON 与数据库映射，知道 Go 1.27 的 `json/v2` 改了什么。
- 用接口做"可测试的设计"：在使用方定义小接口，用假实现替换真实依赖。
- 用 Python 的 dataclass、Pydantic、异常、with、生成器写出等价的代码。

---

## 第一部分：Go 知识点

### 2.1 切片

切片是一个结构：**指向底层数组的指针、长度 `len`、容量 `cap`**。切片本身是值，赋值时拷贝的是这个结构，底层数组共享。

```go
s := []int{1, 2, 3, 4, 5}
s2 := s[1:3]            // len 2，cap 4（容量一直到原数组末尾）
s2[0] = 99              // s 也变了：[1 99 3 4 5]

c := slices.Clone(s2)   // 需要独立副本时显式克隆
c[0] = 1                // 只影响 c

s = append(s, 6)        // 容量不足时分配新数组并拷贝，之后新旧切片不再共享
s = slices.Delete(s, 0, 2) // 删除 [0, 2)
```

要点：

- **创建**：`[]int{1, 2}`；`make([]int, 0, 10)` 预留容量 10；`var s []int` 得到 nil 切片。
- **nil 切片和空切片**：`len` 都是 0，循环和 `append` 行为一致，但 `json.Marshal` 的结果不同，nil 是 `null`，空切片是 `[]`。
- **`append` 可能改变也可能不改变底层数组**，所以结果必须赋回去：`s = append(s, x)`。
- **子切片是视图**。对一个很大的切片取很小一段并长期持有，会让整个大数组无法回收，应该用 `slices.Clone`。
- **三索引切片** `s[low:high:max]` 可以限制容量，防止对子切片 `append` 时覆盖原数组的数据。
- **把切片传给函数**：函数内可以修改元素，但 `append` 之后的长度不会反映到调用方，除非返回新切片或在函数内预先设定长度。
- **数组是另一种东西**：长度是类型的一部分，赋值时整体拷贝。业务代码里很少直接用数组。
- **常用操作用 `slices` 包**：`Sort`、`SortFunc`、`Contains`、`Index`、`Max`、`Min`、`Clone`、`Delete`、`Insert`、`Concat`、`Reverse`、`BinarySearch`。

| | C# | Go | Python |
|---|---|---|---|
| 动态数组 | `List<T>`，引用类型 | slice，值类型结构 + 共享底层数组 | `list` |
| 切片视图 | `Span<T>` | `s[low:high]` | 无，切片得到新列表 |
| 拷贝 | `new List<T>(xs)`、`ToArray()` | `slices.Clone`、`copy` | `list(xs)`、`xs[:]` |
| 追加 | `Add` | `append` | `append` |
| 容量管理 | 自动 | 自动，可 `make` 预分配 | 无 |

### 2.2 map

```go
m := map[string]int{"a": 1}

v, ok := m["b"] // comma-ok：ok 为 false 时 v 是零值。相当于 C# 的 TryGetValue
if !ok {
	m["b"] = 2
}
delete(m, "a")
```

- **nil map 可以读，不能写**。向 nil map 写入会 panic，所以要先 `make` 或用字面量初始化。
- **key 必须可比较**：切片、map、函数不能作 key，结构体的所有字段可比较时可以。
- **遍历顺序是随机的**，而且是刻意随机化的，不要依赖顺序。
- **map 的元素不可寻址**：`m[k].Field = v` 不能编译，要取出结构体、修改后放回。
- **并发读写不安全**：并发写会直接触发致命错误并终止程序，`recover` 也拦不住。阶段 3 讲解解决方案。
- 需要预分配时写 `make(map[string]int, 1000)`。
- **`maps` 包**：`Keys`、`Values`、`Clone`、`Copy`、`Equal`、`DeleteFunc`。`Keys` 和 `Values` 返回迭代器，需要列表时用 `slices.Collect`。

### 2.3 字符串

- 字符串是 **UTF-8 字节序列**，不可变。`len(s)` 是字节数，不是字符数。
- `s[i]` 取到的是一个 `byte`；`for i, r := range s` 按 Unicode 码点（`rune`）遍历。
- 统计字符数用 `utf8.RuneCountInString(s)`。
- 拼接大量字符串用 `strings.Builder`，不要在循环里用 `+`。
- 数字与字符串互转用 `strconv`：`Atoi`、`Itoa`、`ParseInt`、`ParseFloat`、`Quote`。
- 格式化用 `fmt.Sprintf`。常用占位符：`%v` 通用，`+v` 带字段名，`#v` Go 语法，`%T` 类型，`%d` 整数，`%s` 字符串，`%q` 带引号，`%f`、`%.2f` 浮点，`%w` 包装错误。

```go
before, after, found := strings.Cut("k=v", "=") // 代替 Index + 切片
last, rest, _ := strings.CutLast("a=b=c", "=")  // Go 1.27 新增
for word := range strings.FieldsSeq("a b c") { // 迭代器，不产生中间切片
	fmt.Println(word)
}
```

| | C# | Go | Python |
|---|---|---|---|
| 内部编码 | UTF-16 | UTF-8 | 码点 |
| `len` 的含义 | UTF-16 码元数 | 字节数 | 码点数 |
| 单个字符的类型 | `char`（16 位） | `rune`（32 位），或 `byte` | 长度为 1 的 `str` |
| 拼接 | `StringBuilder`、字符串插值 | `strings.Builder`、`fmt.Sprintf` | `"".join(parts)`、f-string |
| 解析数字 | `int.Parse`、`TryParse` | `strconv.Atoi` | `int(s)`，失败抛异常 |

**`"中文"` 的长度**：Go 中 `len` 是 6，C# 中 `Length` 是 2，Python 中 `len` 是 2。

### 2.4 错误处理

`error` 是一个只有 `Error() string` 方法的接口。Go 把错误当作普通值返回，没有异常堆栈，也不需要 `try` / `catch`。

```go
// 1) 哨兵错误：调用方用 errors.Is 判断
var ErrNotFound = errors.New("not found")

// 2) 自定义错误类型：携带上下文，调用方用 errors.As 取出细节
type NotFoundError struct{ ID int }

func (e *NotFoundError) Error() string { return fmt.Sprintf("not found: %d", e.ID) }

// 3) 包装：%w 保留底层错误，errors.Is / errors.As 能穿透包装链
wrapped := fmt.Errorf("load user: %w", &NotFoundError{ID: 7})

fmt.Println(errors.Is(wrapped, ErrNotFound))

var nf *NotFoundError
if errors.As(wrapped, &nf) { // 传统写法
	fmt.Println(nf.ID)
}
if nf, ok := errors.AsType[*NotFoundError](wrapped); ok { // Go 1.26 起：类型安全，不需要预先声明变量
	fmt.Println(nf.ID)
}

// 4) 合并多个错误
joined := errors.Join(strconv.ErrSyntax, os.ErrNotExist)
fmt.Println(errors.Is(joined, os.ErrNotExist)) // true
```

API 速查：

| 函数 | 用途 |
|---|---|
| `errors.New(text)` | 创建简单的错误值 |
| `fmt.Errorf("...: %w", err)` | 包装一个或多个错误，1.20 起支持多个 `%w` |
| `errors.Is(err, target)` | 沿包装链查找是否等于某个哨兵错误 |
| `errors.As(err, &target)` | 沿包装链查找某个具体类型的错误 |
| `errors.AsType[E](err)` | 同上，Go 1.26 新增，返回 `(E, bool)` |
| `errors.Join(errs...)` | 把多个错误合成一个 |
| `errors.Unwrap(err)` | 取出被包装的下一层错误 |

**错误处理惯例**（社区评审会检查这些）：

1. `error` 永远是最后一个返回值，出错时其他返回值给零值。
2. **只处理一次**：要么向上返回，要么记日志，不要两样都做。日志只在最外层记。
3. 向上返回时添加上下文：`fmt.Errorf("save user %d: %w", id, err)`。
4. 需要让调用方**区分**的错误，用哨兵或自定义类型。纯文本的错误只能用来打日志。
5. 哨兵错误的变量名以 `Err` 开头，错误类型名以 `Error` 结尾。
6. 不要忽略错误。确实要忽略时显式写 `_ = err`，表明是有意的。
7. 自定义错误类型用**指针接收者**实现 `Error()`，调用方也用 `errors.AsType[*NotFoundError]`。
8. `go vet` 会报出一种常见的包装错误：把 `*E` 用 `%w` 包装，而 `E` 本身已经实现了 `error`。这会让 `errors.As` 找不到。注意看它的提示。

三种语言的对照：

| | C# | Go | Python |
|---|---|---|---|
| 机制 | 异常，由运行时沿调用栈抛出 | 返回值，必须显式传递 | 异常 |
| 正常路径的代码 | 干净，错误在 `catch` 里 | 每一层都有 `if err != nil` | 干净 |
| 类型区分 | `catch (具体类型)` | `errors.Is` / `errors.As` | `except 具体类型` |
| 忘记处理的后果 | 可能未被捕获而崩溃 | 编译器不报错，但有 `_` 这种显式的痕迹 | 可能未被捕获而崩溃 |
| 保留底层信息 | `InnerException` | `%w` 包装链 | `raise ... from ...` |
| 适用逻辑 | 例外情况确实少见时更简洁 | 错误是预期的一部分（IO、校验、业务规则） | 脚本和原型阶段更快捷 |

### 2.5 defer、panic、recover

```go
f, err := os.Open("a.txt")
if err != nil {
	return err
}
defer f.Close() // 所在函数返回前执行，相当于 C# 的 using
```

- `defer` 按**后进先出**执行，所在函数返回前依次调用，无论函数是正常返回还是发生了 panic。
- **参数在 `defer` 语句执行时就求值**。想引用最终值时用闭包：`defer func() { log(n) }()`。
- `defer` 经常用于：关闭文件和连接、解锁、记录耗时、配合 `recover`。
- **不要在循环里 `defer`**，会把所有调用堆积到函数返回时。把循环体抽成一个函数。
- **`panic` 只用于程序缺陷和不可恢复的错误**，例如数组越界、显式不变量被破坏。业务错误一律用 `error` 返回。
- **`recover` 只能在 `defer` 的函数里直接调用才生效**。通常只在最外层使用，例如 HTTP 中间件里把 panic 转成 500。
- 标准库提供 `MustXxx` 开头的函数（如 `regexp.MustCompile`、`template.Must`），表示出错就 panic，适合用在"初始化必然成功"的场景。

| | C# | Go | Python |
|---|---|---|---|
| 清理资源 | `using`、`finally` | `defer` | `with`、`finally` |
| 不可恢复错误 | 未处理异常 | `panic` | 未处理异常 |
| 兜底拦截 | `catch` | `defer` + `recover` | `except` |
| 可恢复错误的常规表达 | 异常 | 返回值 | 异常 |

### 2.6 struct tag 与反射

```go
type CreateUserReq struct {
	Name  string `json:"name" validate:"required,min=1"`
	Email string `json:"email" validate:"required,email"`
	Age   *int   `json:"age,omitempty" validate:"omitempty,gte=0"`
}
```

- **struct tag** 是挂在字段后的字符串元数据，相当于 C# 的特性（Attribute）。
- 常见的 key：`json`（序列化）、`db`（sqlx）、`gorm`（ORM）、`validate`（校验）、`form` / `uri`（Web 框架的参数绑定）、`yaml`。
- **它只是字符串，编译器不检查**。拼错了不会有任何提示，只会被静默忽略。这是 Go 里最常见的一类低级错误，写 tag 时要仔细，并用测试覆盖。
- 读取 tag 靠 `reflect` 包：`reflect.TypeOf(v).Field(i).Tag.Get("json")`。应用代码一般不需要直接写反射，它主要出现在框架和通用库里。
- 反射的三条规则：从接口值到反射对象，从反射对象回接口值，要修改反射对象其值必须可设置（settable）。
- 反射很慢，能不用就不用。

| | C# | Go | Python |
|---|---|---|---|
| 元数据 | Attribute，有类型，编译期检查 | struct tag，字符串，无检查 | 装饰器、类型注解 |
| 读取方式 | Reflection | `reflect` | `inspect`、`__annotations__`、`dataclasses.fields` |

### 2.7 JSON

```go
type User struct {
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
	Age   *int   `json:"age,omitzero"`
	Secret string `json:"-"` // 不参与序列化
}
```

- `json.Marshal` 和 `json.Unmarshal` 处理 `[]byte`；`json.NewEncoder(w)` 和 `json.NewDecoder(r.Body)` 处理流。
- 只有**导出字段**会被序列化。小写字段静默丢失。
- 标签选项：`-` 忽略该字段；`omitempty` 值为空时省略；`omitzero` 值为零值时省略（Go 1.24 起，对 `time.Time` 这类有明确零值的类型很有用）；`string` 把数字编码成带引号的字符串。
- **区分"没有"和"零"**：`Age int` 无法区分 0 和缺失，用 `*int`。
- **嵌入了结构体的字段会被提升**到外层 JSON 对象。
- 解析到 `map[string]any` 时，数字默认变成 `float64`。要保留精度用 `json.Number`，或定义具体的结构体。
- 自定义序列化：实现 `MarshalJSON` 和 `UnmarshalJSON` 方法。

**Go 1.27 的 `encoding/json/v2`**（本机可用）。v1 的 API 继续有效，但底层已经换成 v2 的实现。v2 更严格，也更可预测：

| 行为 | v1：`encoding/json` | v2：`encoding/json/v2` |
|---|---|---|
| 未知的字段 | 忽略 | 默认忽略；传 `RejectUnknownMembers(true)` 则报错 |
| 字段名大小写 | 不敏感 | **敏感** |
| 重复的键 | 后者覆盖前者 | **报错** |
| 无效的 UTF-8 | 替换 | **报错** |
| 嵌入结构体 | 自动提升 | 自动提升，可用 `embed` 选项显式声明 |

```go
import (
	jsonv2 "encoding/json/v2" // 包名默认也是 json，所以要起别名
)

b, err := jsonv2.Marshal(user)
err = jsonv2.Unmarshal(data, &user, jsonv2.RejectUnknownMembers(true)) // 选项是函数，需要传参
```

学习建议：先用 v1 的 API 写，因为 Gin、GORM 等框架都建立在它上面；知道 v2 的差异即可。新项目里直接用 v2 也完全可行。

| | C# | Go | Python |
|---|---|---|---|
| 库 | System.Text.Json | `encoding/json`，1.27 起有 `json/v2` | `json` 模块；Pydantic |
| 字段改名 | `[JsonPropertyName("name")]` | `json:"name"` 标签 | `alias` 或序列化别名配置 |
| 校验 | 另做 | 不做，需配合 validator | Pydantic 自带 |
| 大小写 | 默认不敏感，可配置 | v1 不敏感，v2 敏感 | 敏感 |

### 2.8 接口深入

**接口值由两部分组成**：动态类型和动态值。这解释了 Go 里最著名的陷阱：

```go
func doWork() error {
	var p *MyError // nil 指针
	return p       // 返回的 error 不等于 nil！
}

func main() {
	err := doWork()
	fmt.Println(err == nil) // false：接口值里装的是"(*MyError, nil)"，类型部分不是 nil
}
```

规则：**函数返回接口类型时，直接返回具体的 `error` 值，不要先存进一个具体类型的指针变量再返回**。

其他要点：

- **方法集**决定能否满足接口。`T` 的方法集只有值接收者的方法；`*T` 的方法集包含值接收者和指针接收者的全部方法。所以"类型 `T` 只能用指针 `*T` 来满足接口"，如果它的方法都是指针接收者。
- **接口可以组合**：`type ReadWriter interface { Reader; Writer }`。小接口组合成大接口，比直接定义大接口更灵活。
- **值得记住的标准接口**：`error`、`fmt.Stringer`、`io.Reader`、`io.Writer`、`io.Closer`、`comparable`、`sort.Interface`。
- **接口的零值是 nil**，声明一个接口变量不赋值，调用它的方法会 panic。
- **`any` 会带来装箱开销**，热点路径上避免大量使用。
- **接口应定义在使用方**。一个包里接口的个数不应该很多。

### 2.9 泛型深入与迭代器

- **约束是接口，可以包含方法和类型集合**：

```go
type Number interface {
	~int | ~int64 | ~float64 // 类型集合
}
```

- 类型集合里的 `~T` 表示"所有底层类型为 T 的类型"，包括你自己定义的 `type Celsius float64`。写 `int` 则只匹配 `int` 本身。
- 类型参数能使用的运算符，必须被类型集合里的**所有**类型支持。例如 `[T ~int | ~float64]` 可以用 `+` 和 `>`；只有方法的约束（如 `fmt.Stringer`）不能做任何算术运算。
- **带类型集合的接口只能用作约束**，不能用来声明普通变量，也几乎不与方法混用。约束里尽量只写类型集合，或只写方法。
- **`comparable`** 表示可以用 `==` 比较，适合做 map key 的泛型工具。
- **推断有局限**：编译器只根据实参推断，不能根据返回值推断。`slices.Clone[int](nil)` 必须显式写。
- **迭代器（Go 1.23 起）**：`iter.Seq[V]` 是"可以被 range 的函数"，`iter.Seq2[K, V]` 产出两个值。

```go
func Range(start, end int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := start; i < end; i++ {
			if !yield(i) { // yield 返回 false 表示调用方提前退出
				return
			}
		}
	}
}

for i := range Range(0, 3) { // 像遍历切片一样遍历函数
	fmt.Print(i)
}

next, stop := iter.Pull(Range(0, 3)) // 转成"拉"的模式
defer stop()
fmt.Println(next())
```

- **不要滥用泛型**。接口能解决的用接口，`any` 能解决的用 `any`，泛型留给"类型无关的数据结构和算法"。

---

## 第二部分：Python 对照

### P2.1 dataclass 与 Pydantic

```python
from dataclasses import dataclass, field
from pydantic import BaseModel, Field, field_validator


@dataclass(frozen=True, slots=True)  # 不可变；slots 省内存且禁止动态加属性
class Point:
    x: float
    y: float


class CreateUserReq(BaseModel):  # 带运行时校验的数据模型
    name: str = Field(min_length=1, max_length=20)
    email: str
    age: int | None = None  # 对应 Go 的 *int：能区分"没有"和 0

    @field_validator("email")
    @classmethod
    def check_email(cls, v: str) -> str:
        if "@" not in v:
            raise ValueError("invalid email")
        return v
```

- `@dataclass` 适合内部数据结构，对应 Go 里普通的 struct。
- Pydantic 的 `BaseModel` 适合**边界上的数据**（请求体、配置、外部接口），它做了 Go 里 `encoding/json` 加 `validator` 两件事：解析、类型转换、校验、清晰的错误信息。
- `age: int | None = None` 对应 Go 的 `*int` 加 `omitempty`。
- Pydantic 的 `model_dump()` 输出字典，`model_json_schema()` 输出 JSON Schema，FastAPI 用它生成 OpenAPI 文档。
- Pydantic 默认会做类型强制转换（`"42"` 变成 `42`），需要严格模式时在配置里设 `strict=True`。

### P2.2 异常体系

```python
class NotFoundError(Exception):
    def __init__(self, item_id: int) -> None:
        super().__init__(f"not found: {item_id}")
        self.item_id = item_id


try:
    load(7)
except NotFoundError as e:
    print(e.item_id)
```

- 内置层次：`BaseException` → `Exception` → `ValueError`、`TypeError`、`KeyError`、`OSError` 等。
- **只捕获具体的异常类型**，不要裸写 `except:`。
- 自定义异常类可以带字段，相当于 Go 的自定义错误类型。
- `raise ... from ...` 保留因果链。
- Python 标准库大量使用异常，例如 `dict` 的 `KeyError`、`int("abc")` 的 `ValueError`，所以"先做再说"（EAFP）是常见风格。

### P2.3 上下文管理器

```python
with open("a.txt", encoding="utf-8") as f:  # 退出 with 块时自动关闭，即使发生异常
    text = f.read()
```

相当于 Go 的 `defer f.Close()` 和 C# 的 `using`。可以自己实现 `__enter__` / `__exit__`，或用 `@contextlib.contextmanager` 把生成器变成上下文管理器。

### P2.4 迭代器与生成器

```python
def range_gen(start: int, end: int):
    for i in range(start, end):
        yield i


for i in range_gen(0, 3):
    print(i)
```

- 含有 `yield` 的函数是生成器函数，调用它返回一个生成器对象，惰性求值。
- 生成器对应 Go 1.23 的 `iter.Seq`：都是"用函数语法写迭代"。
- 生成器表达式 `(x * x for x in xs)` 与推导式语法相近，但不占内存。
- `itertools` 提供大量工具：`islice`、`chain`、`groupby`、`zip_longest`。

### P2.5 装饰器

```python
import functools
import time


def timed(func):
    @functools.wraps(func)  # 保留原函数的名字和文档
    def wrapper(*args, **kwargs):
        start = time.perf_counter()
        result = func(*args, **kwargs)
        print(f"{func.__name__} took {time.perf_counter() - start:.3f}s")
        return result

    return wrapper


@timed
def work() -> None: ...
```

- 装饰器是"接收函数、返回函数"的函数，相当于 Go 的中间件 `func(http.Handler) http.Handler`，以及 C# 的 AOP。
- 用途：计时、重试、缓存（`functools.cache`）、日志、注册路由（FastAPI 的 `@app.get` 就是一个装饰器）。

### P2.6 类型注解

| Go | Python |
|---|---|
| `[]int` | `list[int]` |
| `map[string]int` | `dict[str, int]` |
| `*int`（可空） | `int \| None` |
| 结构体字段可选 | `TypedDict` 中标 `NotRequired` |
| 接口 | `Protocol` |
| 函数类型 `func(int) error` | `Callable[[int], None]` |

注解不会被解释器检查，要用 `uv run mypy 文件名` 做静态检查。

---

## 练习

### Go

| 编号 | 任务 | 验收标准 |
|---|---|---|
| ex01 | `ex01-slices/`：自己实现泛型函数 `Filter`、`Map`、`Chunk`（不使用 `slices` 包） | 对 nil 切片和空切片的行为正确，结果不与输入共享底层数组；有表驱动测试 |
| ex02 | `ex02-wordfreq/main.go`：统计文本词频并输出前 K 个 | 用 map；用 `slices.SortFunc` 排序；测试空输入 |
| ex03 | `ex03-strings/`：实现 `CountRunes(s)` 和模板替换 `Render("Hi {{.Name}}", map)` | `"中文"` 返回 2；`{{.Name}}` 被替换；用 `strings.Builder` |
| ex04 | `ex04-errors/`：实现校验器，返回包含多个 `ValidationError{Field, Msg}` 的错误 | 用 `errors.Join` 合并；调用方用 `errors.AsType` 取出其中一个；哨兵 `ErrEmpty` 能被 `errors.Is` 命中 |
| ex05 | `ex05-json/`：定义"创建用户"的请求和响应模型 | 理解 `omitempty`、`omitzero`、`*int` 的区别；用 `json/v2` 实现拒绝未知字段，并写测试证明 v1 不报错而 v2 报错 |
| ex06 | `ex06-interfaces/`：实现一个统计写入字节数的 `CountingWriter` | 满足 `io.Writer`；能被传给任何接收 `io.Writer` 的函数；测试用 `bytes.Buffer` |
| ex07 | `ex07-iter/`：实现斐波那契数列的 `iter.Seq[int]` 和 `Take(seq, n)` | 能用 `for range` 遍历；`Take` 只计算需要的个数（用测试验证） |

**里程碑 M1**（做完上面的练习后，限时 90 分钟，不看资料）：

写一个 `config` 包，解析下面的文本，得到 `map[string]string`：

```
# 注释
name = godemo
port=8080
empty =
```

要求：

1. 包里有 `Parse(text string) (map[string]string, error)`。
2. 非法的行（没有 `=`）返回自定义错误类型 `ParseError{Line int, Text string}`。
3. 去掉键值两端的空白，跳过空行和以 `#` 开头的行。
4. 表驱动测试覆盖：正常、空输入、只有注释、非法行。
5. 调用方能用 `errors.AsType[*ParseError]` 拿到行号。
6. `gofmt -l` 无输出，`go vet ./...` 无报错。

### Python

| 编号 | 任务 | 验收标准 |
|---|---|---|
| py01 | `py/s02_models.py`：用 Pydantic 定义"用户"模型，含校验器和可选字段 | 非法输入抛出 `ValidationError`；打印 `model_json_schema()` |
| py02 | `py/s02_errors.py`：自定义异常层次，模拟服务层抛出、接口层捕获并转换 | 用 `raise ... from ...`；测试用 `pytest.raises` |
| py03 | `py/s02_context.py`：用 `@contextlib.contextmanager` 实现计时器和"临时切换目录" | 异常路径下也能正确清理 |
| py04 | `py/s02_iters.py`：生成器逐行读取大文本，装饰器统计调用次数 | 不把整个文件读入内存；`functools.wraps` 保留原函数名 |
| py05 | 同一个 `key = value` 配置解析，用 Python 再写一遍（M1 的对照版） | 和 Go 版放在一起比较：错误处理、类型、代码量 |

额外练习：`E:\Go\go-learning-demo` 的 ch02、ch05、ch06。

---

## 自测

1. `s := []int{1,2,3,4,5}`，`t := s[1:3]`，`cap(t)` 是多少？`t[0] = 9` 之后 `s[0]` 和 `s[1]` 分别是多少？
2. 为什么 `append` 的结果必须赋回原变量？
3. 向 nil map 写入会发生什么？并发写 map 呢？能用 `recover` 恢复吗？
4. `errors.Is` 和 `errors.As` 的区别？`errors.AsType` 相比 `errors.As` 好在哪？
5. `fmt.Errorf("...: %v", err)` 和 `%w` 有什么区别？
6. 下面函数返回的 `err == nil` 吗？为什么？

   ```go
   func f() error { var p *MyError; return p }
   ```

7. `defer` 的参数是什么时候求值的？在循环里写 `defer` 有什么问题？
8. struct tag 拼错了会怎样？
9. `omitempty` 和 `omitzero` 的区别？`Age int` 能区分"0 岁"和"没有填"吗？
10. `encoding/json/v2` 与 v1 相比有哪些默认行为的改变？
11. 类型 `T` 的方法都是指针接收者时，`var x Interface = T{}` 能编译吗？
12. 泛型约束里 `~int` 和 `int` 的区别？
13. Python 中 `age: int | None = None` 对应 Go 的什么写法？
14. Python 的装饰器对应 Go 和 C# 的什么概念？

<details>
<summary>参考答案</summary>

1. `cap(t)` 是 4。`s[0]` 是 1，`s[1]` 是 9，因为 `t` 和 `s` 共享底层数组。
2. `append` 在容量不足时会分配新的底层数组，新切片的头（指针、长度、容量）只存在于返回值里。
3. 向 nil map 写入会 panic；并发写会触发致命错误，程序直接终止，`recover` 无效。
4. `Is` 判断是否是某个错误值，`As` 判断是否是某种错误类型并取出。`AsType` 用泛型指定类型，返回 `(值, 是否找到)`，不需要预先声明目标变量，也不会把指针传错。
5. `%v` 只把错误转成文本，包装链断开；`%w` 保留底层错误，`errors.Is` / `errors.As` 能继续向下查找。
6. 不等于 nil。接口值由类型和值两部分组成，类型部分是 `*MyError`，不是 nil。
7. 在 `defer` 语句执行时求值。循环里的 `defer` 会全部堆积到函数返回时才执行。
8. 静默失效，没有任何编译期或运行期提示。
9. `omitempty` 看 JSON 编码后是否为空（空切片、空 map、空字符串也算空）；`omitzero` 看 Go 值是否为零值，或 `IsZero()` 是否为真。`Age int` 不能区分，要用 `*int`。
10. 字段名大小写敏感；重复的键报错；无效 UTF-8 报错；未知的字段仍然默认忽略，但可以用选项要求报错。
11. 不能。`T` 的方法集里没有指针接收者的方法，应该用 `&T{}`。
12. `~int` 匹配所有底层类型是 `int` 的类型（包括自定义的 `type ID int`）；`int` 只匹配 `int` 本身。
13. `Age *int` 配合 `json:"age,omitempty"`（或 `omitzero`）。
14. Go 的中间件（`func(http.Handler) http.Handler`）；C# 的 AOP、特性配合拦截器。

</details>

## 延伸阅读

- [Go by Example](https://gobyexample.com/)：Slices、Maps、Range、Strings and Runes、Errors、Panic、Recover、JSON、Struct Tags。
- [Effective Go](https://go.dev/doc/effective_go)：Allocation with `new`、Arrays、Slices、Maps、Printing、The init function、Errors、Interfaces and other types、Generics。
- [Go 官方博客的 "Go Slices: usage and internals"](https://go.dev/blog/slices-intro)：讲清切片的底层结构。
- [Go 官方博客的 "Error handling and Go"](https://go.dev/blog/error-handling-and-go) 和 ["Working with Errors in Go 1.13"](https://go.dev/blog/go1.13-errors)。
- [Go 1.27 发布说明](https://go.dev/doc/go1.27)：`encoding/json/v2` 一节。
- [100 Go Mistakes](https://github.com/teivah/100-go-mistakes)：第 3 至 6 章（切片、map、字符串、错误）。
- [Pydantic 文档](https://docs.pydantic.dev/)：Models、Fields、Validators。
- [Python 官方教程（中文）](https://docs.python.org/zh-cn/3.12/tutorial/)：第 8 章（错误和异常）、第 9 章（类，重点看生成器和迭代器）。
- 下一阶段：[阶段 3 并发](../stage03-concurrency/README.md)。

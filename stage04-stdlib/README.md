# 阶段 4：标准库与工程化

> 预计 3 天，每天约 3 小时。代码写在 [`go/`](go/) 和 [`py/`](py/)。
> 本阶段结束时完成里程碑 M3：只用标准库写出一个可上线的 JSON API。

## 学完能做到

- 只用标准库写出带中间件、JSON、优雅关闭的 HTTP 服务。
- 用 `testing` 写表驱动测试、基准测试和 HTTP 测试。
- 按 `cmd/` + `internal/` 组织项目，理解 `go.mod` 的每个部分。
- 熟练使用 gofmt、go vet、golangci-lint。
- Python 线：熟练使用 pytest、ruff、mypy，理解 WSGI 与 ASGI。

Go 的一个突出特点：**标准库足够写出生产级服务**。很多公司在框架出现之前就是这么做的，直至今日仍然如此。先学标准库再用框架，你才知道框架替你做了什么。

---

## 第一部分：Go 知识点

### 4.1 net/http

核心只有两个东西：

```go
type Handler interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}
```

以及一个路由器 `http.ServeMux`。Go 1.22 起，`ServeMux` 支持在模式里写 HTTP 方法和通配符：

```go
mux := http.NewServeMux()

mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(map[string]string{"id": id})
})

mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest) // 写状态码和文本正文
		return
	}
	w.WriteHeader(http.StatusCreated)
})
```

路由模式：

| 模式 | 含义 |
|---|---|
| `/users/{id}` | 匹配单段，`r.PathValue("id")` 取值 |
| `/files/{path...}` | 匹配剩余所有路径段 |
| `/static/` | 前缀匹配，以 `/static/` 开头的都匹配 |
| `/` | 匹配所有 |
| `GET /users` | 只匹配 GET 方法 |
| `example.com/` | 限定主机名 |

两个模式互相冲突时，注册时会直接 panic，例如 `/users/{id}` 和 `/users/{name}`。

**中间件**是一个"接收 Handler、返回 Handler"的函数，和 ASP.NET Core 的 `app.Use` 几乎同构：

```go
func withLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "dur", time.Since(start))
	})
}

srv := &http.Server{
	Addr:              ":8080",
	Handler:           withLog(mux),
	ReadHeaderTimeout: 5 * time.Second, // 生产环境必须设置超时，否则慢速连接会耗尽资源
	ReadTimeout:       10 * time.Second,
	WriteTimeout:      30 * time.Second,
	IdleTimeout:       120 * time.Second,
}
```

其他常用能力：

- **`Request`**：`r.Method`、`r.URL`、`r.Header`、`r.Body`（一个 `io.ReadCloser`）、`r.Context()`、`r.URL.Query()`、`r.PathValue()`、`r.Cookie()`。
- **`ResponseWriter`**：`Header()` 要在写正文之前设置；`WriteHeader(code)` 只能调用一次；不调用则默认 200。
- **`http.Client`**：`client.Get(url)`、`client.Do(req)`。**复用同一个 Client**，它内部有连接池，每次新建会浪费连接。设置 `Timeout`。
- **静态文件**：`http.FileServer(http.Dir("static"))` 配合 `http.StripPrefix`。
- **`go:embed`**：把静态文件编译进二进制，部署时只需要一个文件。
- **模板**：`html/template` 自动做 HTML 转义，防止 XSS。
- **反向代理**：`httputil.ReverseProxy`，用 `Rewrite` 字段修改请求，旧的 `Director` 已被弃用。
- **CORS**：Go 1.25 起 `net/http` 自带 `CrossOriginProtection`，小型服务不必引入第三方库。
- **body 必须读完或关闭**，否则连接无法复用。

| ASP.NET Core | Go 标准库 |
|---|---|
| `app.MapGet("/users/{id}", ...)` | `mux.HandleFunc("GET /users/{id}", ...)` |
| `app.Use(...)` | `func(http.Handler) http.Handler`，包在 Handler 外面 |
| `builder.Services` | 没有，手动把依赖传进处理函数 |
| `IFormCollection`、模型绑定 | 手动调用 `r.ParseForm()` 或 `json.NewDecoder` |
| 自动的 400 / 415 状态码 | 自己判断并返回 |
| Kestrel | `http.Server` |

### 4.2 io

整个 Go 的 IO 建立在两个小接口上：

```go
type Reader interface {
	Read(p []byte) (n int, err error)
}
type Writer interface {
	Write(p []byte) (n int, err error)
}
```

文件、网络连接、HTTP 的请求体和响应体、压缩流、哈希、内存缓冲全部实现它们，所以可以任意组合：

- `bufio.NewReader(r)`：加缓冲。`bufio.Scanner` 按行读取。
- `io.Copy(dst, src)`：流式复制，不需要把内容全部读进内存。
- `io.ReadAll(r)`：读出全部内容。确定内容不大时才用。
- `io.LimitReader(r, n)`：限制读取量，处理不可信的输入时必备。
- `io.MultiWriter(w1, w2)`：同时写到多处。`io.TeeReader(r, w)`：读取的同时写一份副本。
- `strings.NewReader(s)`、`bytes.NewBuffer(b)`：把字符串和字节切片变成 Reader。

文件操作：`os.Open`、`os.ReadFile`、`os.WriteFile`、`os.Create`、`os.MkdirAll`。路径拼接用 `path/filepath`，它会处理平台差异，不要手写分隔符。

| | C# | Go | Python |
|---|---|---|---|
| 流抽象 | `Stream` | `io.Reader` / `io.Writer` | 文件对象、`io` 模块 |
| 读全部 | `File.ReadAllText` | `os.ReadFile` | `f.read()` |
| 按行读 | `File.ReadLines` | `bufio.Scanner` | `for line in f` |
| 内存流 | `MemoryStream` | `bytes.Buffer` | `io.StringIO` |

### 4.3 database/sql 入门

```go
import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql" // 空白导入：只为了执行 init() 注册驱动
)

db, err := sql.Open("mysql", "user:pass@tcp(127.0.0.1:3306)/demo") // 不会立刻连接，只是准备好连接池
if err != nil {
	return err
}
defer db.Close()

if err := db.PingContext(ctx); err != nil { // 真正验证连接
	return err
}

var name string
err = db.QueryRowContext(ctx, "SELECT name FROM users WHERE id = ?", 1).Scan(&name)
if errors.Is(err, sql.ErrNoRows) {
	// 没有这条记录
}
```

- `Open` 不验证连接，所以启动时调用 `Ping`。
- **占位符**因数据库而异：MySQL 用 `?`，PostgreSQL 用 `$1`。**永远用占位符传参，不要拼接 SQL**。
- `QueryRowContext` 取单行，`QueryContext` 取多行（用完要 `rows.Close()`），`ExecContext` 用于增删改。
- 驱动通过**空白导入**注册：`_ "包路径"` 表示只用它的副作用。
- **SQLite 驱动的选择**：`github.com/mattn/go-sqlite3` 依赖 cgo，需要 C 编译器，交叉编译也会变麻烦。本仓库统一使用纯 Go 实现的 `modernc.org/sqlite`。MySQL 和 PostgreSQL 的驱动都是纯 Go。

### 4.4 testing

测试放在与被测代码同目录的 `*_test.go` 文件里。示例：[`stage01-basics/go/generics/generics_test.go`](../stage01-basics/go/generics/generics_test.go)。

```go
func TestMax(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{"a bigger", 3, 1, 3},
		{"equal", 2, 2, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel() // 子测试并行执行
			if got := Max(tt.a, tt.b); got != tt.want {
				t.Errorf("Max(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
```

要点：

- **表驱动测试**是 Go 最主流的写法，相当于 xUnit 的 `[Theory]` 加 `[InlineData]`。
- `t.Errorf` 标记失败并继续，`t.Fatalf` 标记失败并立即退出当前测试。
- 常用辅助：`t.Helper()` 标记辅助函数，让报错指向调用处；`t.Cleanup(f)` 注册清理，相当于 `defer`；`t.TempDir()` 临时目录；`t.Setenv()` 设置环境变量；`t.Skip()` 跳过；`t.Context()` 得到随测试结束而取消的 context。
- **Example 测试**：带 `// Output:` 注释的示例会被执行并比对输出，同时出现在文档里。
- **同包还是外包**：`package foo` 可以测试未导出的函数，`package foo_test` 只能访问导出 API，更接近使用者的视角。
- **HTTP 测试**用 `httptest`：`httptest.NewRecorder()` 检查响应，`httptest.NewServer(h)` 起真实的本地服务。
- **虚拟时间**用 `testing/synctest`（Go 1.25 起）：在一个"气泡"里，`time.Sleep` 立刻返回，时钟自动推进，让并发测试瞬间完成。

```go
func TestBubble(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now() // 气泡里的时间是 2000-01-01 00:00:00 UTC
		go func() {
			time.Sleep(time.Hour) // 不会真的等待
			t.Log("1h later:", time.Since(start))
		}()
		synctest.Wait() // 等气泡内其他 goroutine 都阻塞
	})
}
```

**基准测试**用 `*testing.B`。Go 1.24 起推荐 `b.Loop()`，编译器能更好地优化，也不会把循环外的初始化算进耗时：

```go
func BenchmarkWork(b *testing.B) {
	for b.Loop() {
		work()
	}
}
```

运行：`go test -bench=. -benchmem`。

**模糊测试**用 `func FuzzXxx(f *testing.F)`，`go test -fuzz=FuzzXxx` 自动生成随机输入。

**覆盖率**：`go test -cover`，或 `go test -coverprofile=cover.out` 后执行 `go tool cover -html=cover.out`。

**常用参数**：

| 参数 | 作用 |
|---|---|
| `-run 名字` | 只运行匹配的测试，支持正则 |
| `-v` | 显示每个测试的输出 |
| `-count=1` | 禁用测试缓存 |
| `-race` | 开启竞态检测 |
| `-short` | 跳过标记为耗时长的测试 |
| `-timeout 30s` | 整体超时 |
| `-failfast` | 第一个失败后停止 |

**第三方工具**：`testify` 提供 `assert`、`require` 和 mock；`gomock` / `mockery` 生成接口的 mock。但 Go 社区普遍认为标准库的测试功能已经够用，很多项目不使用断言库，而是手写 fake 实现（见 4.5 的分层）。

| | xUnit | Go testing | pytest |
|---|---|---|---|
| 测试函数 | `[Fact] void Test1()` | `func Test1(t *testing.T)` | `def test_1():` |
| 参数化 | `[Theory]` + `[InlineData]` | 表驱动加 `t.Run` | `@pytest.mark.parametrize` |
| 子测试 | `[Theory]` 的每行 | `t.Run("名字", ...)` | 参数化的每个实例 |
| 前置与收尾 | 构造函数、`IDisposable` | `t.Cleanup` | fixture 的 `yield` |
| 临时目录 | 自己创建 | `t.TempDir()` | `tmp_path` fixture |
| mock | Moq、NSubstitute | gomock、testify，或手写 fake | `unittest.mock` |
| HTTP 测试 | `WebApplicationFactory` | `httptest` | `TestClient` |

### 4.5 项目结构与模块

学习阶段一个目录几个文件就够。服务变复杂后，社区最通用的布局是：

```
myapp/
├── cmd/
│   ├── server/main.go        # 每个可执行程序一个目录，main 里只做"组装"
│   └── migrate/main.go
├── internal/                 # 只能被本模块内的代码导入，由编译器强制
│   ├── handler/              # HTTP 层：解析请求、调用 service、写响应
│   ├── service/              # 业务逻辑；在这里定义它需要的接口
│   ├── repository/           # 数据访问；实现 service 定义的接口
│   └── config/
├── api/                      # OpenAPI、proto 等接口定义（可选）
├── migrations/               # 数据库迁移文件
├── go.mod
├── go.sum
└── Dockerfile
```

- **`cmd/`**：每个子目录一个 `main`。`main` 函数尽量薄：读配置、创建依赖、启动、等待退出信号。
- **`internal/`**：一种语言级的访问控制，外部模块无法导入其中的包。业务代码默认放这里。
- **`pkg/`**：可以给外部用的公共库。只有确实有外部使用者时才需要。
- **分层与依赖方向**：`handler` 依赖 `service`，`service` 依赖 `repository`。**接口定义在使用方**（`service` 里写 `type UserRepository interface`），`repository` 包不需要知道接口的存在。这样测试 `service` 时可以直接用手写的假实现。
- **Go 禁止循环导入**。两个包互相导入会编译失败，这会强迫你理清依赖方向。遇到循环导入时，通常是把公共类型抽到一个更底层的包。
- **不要求目录分层**，但要求**依赖方向清晰、包的内聚性高**。

**go.mod** 的组成：

```go
module github.com/you/myapp // 模块路径，也是导入路径的前缀

go 1.27.4 // 最低 Go 版本，同时决定启用的语言特性

require (
	github.com/go-sql-driver/mysql v1.2.3 // 直接依赖（版本号仅为示意）
	golang.org/x/text v0.0.0            // indirect 表示间接依赖，由工具自动维护
)

replace github.com/you/common => ../common // 本地调试时替换为磁盘上的路径，提交前删掉
```

常用命令：

| 命令 | 作用 |
|---|---|
| `go get 包路径` | 添加或升级依赖，可加 `@版本` |
| `go mod tidy` | **添加缺的、删掉没用的**。改完代码后必跑 |
| `go mod download` | 下载依赖 |
| `go mod vendor` | 把依赖复制到 vendor 目录，离线构建 |
| `go work init ./a ./b` | 多模块本地联调，不修改各自的 `go.mod` |
| `go install 包路径@版本` | 安装命令行工具到 `GOPATH/bin` |

- `go.sum` 记录每个依赖的哈希，保证可重现构建。**`go.mod` 和 `go.sum` 都要提交到版本库**。
- **主版本 2 及以上的模块，路径要带版本后缀**：`github.com/you/pkg/v2`。
- **模块代理**：`GOPROXY` 指定下载代理，本机已配置为 `goproxy.cn`。私有仓库通过 `GOPRIVATE` 设置不走代理和校验。
- **交叉编译**：设置 `GOOS`（如 `linux`、`windows`、`darwin`）和 `GOARCH`（如 `amd64`、`arm64`）后执行 `go build`。纯 Go 代码不需要任何工具链。`go tool dist list` 列出所有支持的平台。
- **`CGO_ENABLED=0`** 关闭 cgo，得到完全静态的二进制，推荐用于容器。
- **构建信息**：`go build -ldflags "-s -w -X main.version=1.2.3"` 去掉调试符号并注入版本号；`go version -m 文件` 查看某个二进制的构建信息。
- **构建约束**：文件名后缀 `_windows.go`、`_linux.go`，或文件顶部的 `//go:build` 注释，指定文件只在特定平台或条件下编译。
- **`go generate`**：在注释里写生成代码的命令，配合 stringer、mockgen、sqlc 等工具使用。

### 4.6 工具链

| 工具 | 命令 | 作用 |
|---|---|---|
| gofmt | `gofmt -l .` 列出未格式化的文件，`gofmt -w .` 修改 | 格式化。**没有任何配置项**，全社区同一风格 |
| go vet | `go vet ./...` | 找出可疑代码：格式化参数不匹配、拷贝锁、忘记取消 context 等 |
| staticcheck | `staticcheck ./...` | 更严格的静态检查，本机已安装 |
| golangci-lint | `golangci-lint run` | 聚合上百个 linter，事实上的标准 |
| go fix | `go fix ./...` | Go 1.26 重做，自动把代码升级到现代写法 |
| go doc | `go doc net/http.ServeMux` | 查看文档。Go 1.27 起支持 `包路径@版本` 和 `-ex` 列出示例 |
| air | `air` | 热重载，需要安装 |

- **gofmt 是强制的社会规范**。不按 gofmt 的格式提交代码，会被评审直接退回。编辑器保存时自动格式化即可。
- goimports 在 gofmt 的基础上自动增删 import，gopls 已内置。
- **调试**：本机已安装 `dlv`（Delve），也可以用 GoLand 或 VS Code 的图形界面调试。
- **本机已安装的工具**：gopls（语言服务器）、dlv（调试器）、goimports、staticcheck。
- **golangci-lint 的安装**：用 winget、scoop、choco 或官网的可执行文件，具体命令见其[文档](https://golangci-lint.run/welcome/install/)。

### 4.7 日志、配置、时间

**`log/slog`**（Go 1.21 起）是标准库的结构化日志：

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
logger.Info("user created", "id", 42, "name", "Ada") // 键值对，输出成 JSON
logger.Error("db failed", "err", err)
```

- 处理器有文本和 JSON 两种，可以设置最低级别。
- `logger.With("request_id", id)` 派生出带固定字段的 logger。
- 第三方的高性能日志库：zap、zerolog。学习阶段 `slog` 足够。

**配置**：优先级从高到低是**命令行参数 > 环境变量 > 配置文件 > 默认值**。学习阶段用 `flag` 包加 `os.Getenv` 就够。把配置读进一个 struct，启动时一次性完成并校验。

**`time`**：

- `time.Duration` 是带单位的时长：`5 * time.Second`。
- **格式化使用参考时间** `2006-01-02 15:04:05`（1 月 2 日 3 点 4 分 5 秒 2006 年），不是 `yyyy-MM-dd`。
- `time.Now()` 带时区信息，存储和传输用 UTC。
- 用 `==` 比较两个 `time.Time` 不可靠，用 `Equal`。

---

## 第二部分：Python 对照

### P4.1 pytest 进阶

```python
import pytest


@pytest.fixture  # 每个测试函数调用前后创建和清理一次
def sample_list() -> list[int]:
    return [3, 1, 2]


def test_sorted(sample_list: list[int]) -> None:  # 按参数名自动注入
    assert sorted(sample_list) == [1, 2, 3]


@pytest.fixture(scope="session")  # 整个测试会话只创建一次
def engine(): ...


@pytest.fixture
def db(engine):  # 依赖另一个 fixture，类似 FastAPI 的 Depends
    with Session(engine) as session:
        yield session  # yield 之前是准备，之后是清理


def test_missing(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setenv("APP_ENV", "test")  # 测试结束后自动还原
    monkeypatch.setattr(math, "sqrt", lambda x: 0)
```

- **fixture** 相当于测试的依赖注入：`conftest.py` 里定义的 fixture 对整个目录可见。
- 作用域：`function`（默认）、`class`、`module`、`session`。
- `tmp_path` 提供临时目录，相当于 Go 的 `t.TempDir()`。
- 内置 fixture 的通用注册方式是 `@pytest.mark.usefixtures("名字")`。

### P4.2 ruff 与 mypy

```bash
uv run ruff check .            # lint
uv run ruff check . --fix      # 自动修复
uv run ruff format .           # 格式化
uv run mypy 目录或文件          # 类型检查
```

- **ruff** 用 Rust 编写，同时替代 flake8、isort、black 等工具，几毫秒跑完整个仓库。规则在 `pyproject.toml` 的 `[tool.ruff]` 里配置，本仓库启用了基础风格、未使用变量、import 排序、常见 bug 和新语法五组规则。
- **mypy** 是静态类型检查器。Python 没有编译期，mypy 是获得"Go 和 C# 那种类型安全"的唯一途径。新项目建议从一开始就写注解并跑 mypy。

### P4.3 Python 项目结构

```
myapp/
├── pyproject.toml    # 项目元数据、依赖、工具配置，相当于 go.mod 加各种工具的配置文件
├── uv.lock           # 锁文件，相当于 go.sum
├── src/myapp/        # 源码包（src 布局，避免误导入到未安装的本地目录）
│   ├── __init__.py
│   ├── api/
│   ├── services/
│   └── repositories/
└── tests/
```

| | Go | Python |
|---|---|---|
| 依赖声明 | `go.mod` | `pyproject.toml` |
| 锁文件 | `go.sum` | `uv.lock` |
| 添加依赖 | `go get` | `uv add` |
| 同步环境 | `go mod download` | `uv sync` |
| 导入单位 | 目录即包 | `.py` 文件即模块 |
| 访问控制 | `internal/` 编译器强制 | 无，靠约定 |
| 循环导入 | 编译错误 | 运行时报错或行为诡异 |

### P4.4 WSGI 与 ASGI

Python 的应用需要放在一个服务器后面运行，开发时用：

```bash
uv run uvicorn main:app --reload    # ASGI：FastAPI
uv run flask --app main run --debug # WSGI：Flask
```

生产环境：Linux 上通常用 gunicorn 管理 uvicorn worker，Windows 上用 waitress。**每个 worker 是一个进程**，并发能力由 worker 数量决定，这一点与 Go 和 .NET 的单进程模型差别很大。详见 [Python 框架全景](../docs/02-Python框架全景.md) 第 2 节。

---

## 练习

### Go

| 编号 | 任务 | 验收标准 |
|---|---|---|
| ex01 | `ex01-todo/`：用标准库写一个内存版的 Todo API，包含列表、创建、查询、删除 | 路由使用方法加通配符的写法；带日志中间件和 recover 中间件；支持优雅关闭 |
| ex02 | `ex01-todo/` 的测试 | 用 `httptest` 给每个接口写测试，至少覆盖 200、201、400、404 |
| ex03 | `ex03-wc/main.go`：命令行词频统计，用 `flag` 解析参数，`bufio.Scanner` 按行读取 | 能处理大文件而不占内存；用 `-` 表示从标准输入读 |
| ex04 | `ex04-notes/`：用 `database/sql` 加 `modernc.org/sqlite` 写一个备忘录的命令行工具 | 全部使用占位符传参；实现增、查、删；给仓库层写测试 |
| ex05 | `ex05-jsonapi/`：把 ex01 重构成 `cmd/server` 加 `internal/handler`、`internal/service`、`internal/repository` | `handler` 只负责 HTTP，`service` 不认识 `http` 包；`service` 用手写的假仓库做单元测试 |
| ex06 | 工具链练习 | `gofmt -l .` 无输出；`go vet ./...` 无报错；安装 golangci-lint 并跑通；给一个函数写基准测试并对比优化前后的结果 |

**里程碑 M3**（限时 2 小时，不看资料）：一个"书签收藏"的 JSON API，只用标准库。

- 接口：列表（支持分页）、创建、查询、删除。
- 日志中间件记录方法、路径、状态码、耗时；recover 中间件把 panic 转成 500。
- `http.Server` 设置合理的超时，Ctrl+C 时优雅关闭。
- 目录按 `cmd/` 加 `internal/` 分层，`service` 层有单元测试，HTTP 层有 `httptest` 测试。

### Python

| 编号 | 任务 | 验收标准 |
|---|---|---|
| py01 | `py/s04_fixtures.py` + `test_s04_fixtures.py`：练习 fixture 的作用域、依赖、`yield` 清理、`monkeypatch`、`tmp_path` | 每种各写一个测试 |
| py02 | `py/s04_todo.py`：只用标准库 `http.server` 写出和 Go 版 ex01 相同的 Todo API | 体会没有路由、没有自动 JSON 处理时的繁琐，为阶段 5 做铺垫 |
| py03 | 工具链练习 | 对整个仓库运行 `uv run ruff check .` 和 `uv run ruff format --check .`，全部通过；给 `s04_todo.py` 加类型注解并通过 `uv run mypy` |

额外练习：`E:\Go\go-learning-demo` 的 ch08、ch09。

---

## 自测

1. `ServeMux` 的模式 `/users/{id}` 和 `/users/{name}` 同时注册会怎样？
2. Go 标准库里"中间件"的函数签名是什么？
3. `http.Server` 为什么要设置超时？至少说出两个超时字段。
4. 为什么应该复用 `http.Client`？
5. `io.Reader` 接口只有一个什么方法？`io.Copy` 的好处是什么？
6. `sql.Open` 之后为什么还要调用 `Ping`？
7. 空白导入 `_ "包路径"` 的作用是什么？
8. 表驱动测试相比逐个写测试函数有什么好处？
9. `b.Loop()` 是在哪个版本引入的？相比 `for i := 0; i < b.N; i++` 好在哪？
10. `internal/` 目录有什么特殊性？`service` 层需要的接口应该定义在哪个包？
11. `go mod tidy` 做什么？`go.sum` 为什么要提交？
12. gofmt 有配置项吗？
13. 在 Linux 上构建 Windows 可执行文件需要什么工具链？
14. `time` 包格式化时为什么要写 `2006-01-02`？
15. pytest 的 fixture 和 Go 里"手写 fake 实现"分别解决了什么问题？
16. WSGI 与 ASGI 的主要区别是什么？

<details>
<summary>参考答案</summary>

1. 注册时 panic，两个模式互相冲突。
2. `func(http.Handler) http.Handler`。
3. 防止慢速或恶意的连接长期占用资源。`ReadHeaderTimeout`、`ReadTimeout`、`WriteTimeout`、`IdleTimeout`。
4. `Client` 内部有连接池，复用可以保持长连接，避免每次都建立新连接。
5. `Read(p []byte) (n int, err error)`。`io.Copy` 流式复制，不需要把全部内容读入内存。
6. `Open` 只构造连接池，不建立连接；`Ping` 才真正连接数据库，能尽早发现配置错误。
7. 只执行包的 `init()`，不使用其中的标识符。常用于注册数据库驱动。
8. 用例集中成一张表，容易增加用例，每个用例有独立的名字，可以单独运行。
9. Go 1.24。更简洁，防止把初始化和收尾的耗时算进结果，也不会阻止循环体的内联优化。
10. 只能被它的父目录树之内的代码导入，外部模块无法引用。接口定义在 `service` 包，也就是使用方。
11. 补齐缺少的依赖并删除不再使用的依赖。`go.sum` 记录依赖的哈希，保证构建可重现，并防止依赖被篡改。
12. 没有。格式是语言的一部分，没有可争论的空间。
13. 不需要任何额外工具，设置 `GOOS=windows` 后执行 `go build` 即可。
14. Go 用"1 月 2 日 3 点 4 分 5 秒 2006 年"这个参考时间的各部分作为占位符。
15. fixture 为测试提供预先准备好的对象和环境，并自动清理。手写 fake 让被测代码不依赖真实的外部系统，用接口或鸭子类型替换实现。
16. WSGI 是同步的，一个请求占用一个线程或进程，不支持长连接；ASGI 是异步的，基于 asyncio，支持 WebSocket 和长连接。

</details>

## 延伸阅读

- [Go 官方文档 "Organizing a Go module"](https://go.dev/doc/modules/layout)：项目布局的官方态度。
- [Go 官方文档 "How to Write Go Code"](https://go.dev/doc/code)。
- [Go 官方博客的 "JSON and Go"](https://go.dev/blog/json) 和 ["Routing Enhancements for Go 1.22"](https://go.dev/blog/routing-enhancements)。
- [Go 官方博客的 "Structured logging with slog"](https://go.dev/blog/slog)。
- [Go 官方博客的 "The cover story"](https://go.dev/blog/cover) 与 ["Profiling Go Programs"](https://go.dev/blog/pprof)。
- [Go wiki "CodeReviewComments"](https://go.dev/wiki/CodeReviewComments)：全部读完，20 分钟。
- [Go 文档注释约定](https://go.dev/comment/doc)：注释的写法，`go doc` 会直接展示。
- [golangci-lint 文档](https://golangci-lint.run/)。
- [pytest 文档](https://docs.pytest.org/)：How to write and report assertions in tests、Fixtures、Monkeypatch。
- [mypy 文档](https://mypy-lang.org/)。
- 下一阶段：[阶段 5 Web 框架](../stage05-web/README.md)。

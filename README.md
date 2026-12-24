# godemo：从 .NET 到 Go 的系统学习仓库（并行对照 Python）

为有 .NET 后端经验的开发者设计的 Go 学习仓库：**分阶段、有路线图，每个知识点都带 C# / .NET 对照，并有一条 Python 对照线**。环境已配置好，示例代码和测试都已在本机验证通过。

## 从哪里开始

1. **先读 [学习计划总览](docs/00-学习计划.md)**：路线图、两种节奏、6 个里程碑、学习方法、资源清单。
2. **从 [阶段 1](stage01-basics/README.md) 开始**：每个阶段的 `README.md` 就是教材，按"知识点 → 三方对照 → 练习 → 自测"的顺序走。
3. **学习时随时查 [Go ↔ .NET ↔ Python 对照速查](docs/01-Go与.NET对照速查.md)**：一页式对照表和版本速览。
4. **进入 Web 框架之前读 [Python 框架全景](docs/02-Python框架全景.md)**：FastAPI、Flask、Django 的特点和选型。

路线图一览（每天约 3 小时）：

| 阶段 | 目录 | 主题 | 时长 |
|---|---|---|---|
| 0 | 本文件 | 环境与工具链 | 0.5 天 |
| 1 | [`stage01-basics/`](stage01-basics/README.md) | Go 语法速通，对照 C#；Python 入门 | 3 天 |
| 2 | [`stage02-types/`](stage02-types/README.md) | 切片、map、字符串、错误、JSON、接口、泛型 | 4 天 |
| 3 | [`stage03-concurrency/`](stage03-concurrency/README.md) | goroutine、channel、select、sync、context | 3 天 |
| 4 | [`stage04-stdlib/`](stage04-stdlib/README.md) | net/http、io、testing、项目结构、工具链 | 3 天 |
| 5 | [`stage05-web/`](stage05-web/README.md) | Gin 深入与框架横评；FastAPI、Flask、Django | 4 天 |
| 6 | [`stage06-data/`](stage06-data/README.md) | SQL、ORM、迁移、Redis、消息队列、认证 | 4 天 |
| 7 | [`stage07-microservice/`](stage07-microservice/README.md) | gRPC、Kitex / Hertz、可观测性、Docker、K8s | 4 天 |
| 8 | [`stage08-capstone/`](stage08-capstone/README.md) | 实战项目 TaskFlow，Go 版与 Python 版 | 7–10 天 |
| 9 | [`stage09-advanced/`](stage09-advanced/README.md) | 运行时、pprof、常见坑、设计模式 | 持续 |

- **快速通道**：阶段 0 到 5，约 17 天，能独立写出带测试的 REST API。
- **完整通道**：阶段 0 到 8，约 37 天，再加上数据库、缓存、消息队列、gRPC、Docker 和一个完整项目。

## 目录结构

```
godemo/
├── README.md                  ← 本文件
├── docs/                      ← 总纲
│   ├── 00-学习计划.md
│   ├── 01-Go与.NET对照速查.md
│   └── 02-Python框架全景.md
├── stage01-basics/ … stage09-advanced/
│   ├── README.md              ← 该阶段的知识点、对照、练习、自测
│   ├── go/                    ← Go 代码
│   └── py/                    ← Python 对照代码
├── go.mod / go.sum            ← Go 模块定义
├── pyproject.toml / uv.lock   ← Python 依赖与工具配置
└── .gitignore
```

## 快速开始

所有命令都在仓库根目录执行。

**Go**：

```bash
go run ./stage01-basics/go/hello     # 运行一个示例
go test ./... -v                     # 运行全部测试
go vet ./...                         # 静态检查
gofmt -l .                           # 列出格式不符合规范的文件，无输出表示全部合格
```

**Python**（虚拟环境 `.venv` 已创建并安装好依赖，`uv run` 会自动使用它）：

```bash
uv run python stage01-basics/py/s01_hello.py   # 运行一个示例
uv run pytest                                   # 运行全部测试
uv run ruff check .                             # lint
uv run ruff format --check .                    # 格式检查
```

如果 `.venv` 丢失，或者 `pyproject.toml` 有改动，执行 `uv sync` 重新安装。

## 本机环境

| 项目 | 状态 |
|---|---|
| Go | 1.27.4，模块代理已设为 `goproxy.cn` |
| Go 工具 | 已安装 gopls、dlv、goimports、staticcheck；另有 hz、kitex、thriftgo（CloudWeGo 工具链） |
| C 编译器 | MSYS2 UCRT64 gcc 16.2.0（`C:\msys64\ucrt64\bin`），供 `go test -race` 和 cgo 使用 |
| Python | 3.12.2，uv 0.13.9，pip 与 uv 都使用清华镜像 |
| .NET | 9.0.308 |
| Docker | Docker Desktop，已拉取 `golang:1.27` 镜像（Go 1.27.5），缓存卷 `godemo-gomod`、`godemo-gocache` |
| WSL | `Ubuntu-24.04`（默认用户 `pql`），已装 Go 1.27.4，模块代理 `goproxy.cn` |
| 编辑器 | 你的机器上同时有 GoLand 和 VS Code，两者都可以 |

### C 编译器与竞态检测（已配置好）

竞态检测器（`go test -race`）和 cgo 需要 gcc。本机 PATH 上原有的 `C:\usr\local\bin\gcc.exe` 是 1994 年的旧版本，无法使用。这个问题在 2026-12-22 已经处理完毕：

- 安装了 MSYS2 的 UCRT64 工具链：`C:\msys64\ucrt64\bin\gcc.exe`，版本 16.2.0。pacman 的下载源已把清华镜像排在最前面。
- `C:\msys64\ucrt64\bin` 已加入**用户 PATH**，排在末尾，不会遮蔽系统自带的工具。
- `C:\usr\local\bin` 已从**系统 PATH** 移除。目录里的文件都还在，只是不再能按名字直接找到。
- 修改前的两个 PATH 值备份在 `C:\Users\Administrator\PATH-backup-20261222-153859`。其中的 `.txt` 是原始值；`.reg` 文件包含该注册表项下的**全部**环境变量，导入会整体恢复。只想撤销这次改动的话，对照 `machine-PATH.txt` 把 `C:\usr\local\bin` 加回系统 PATH，再从用户 PATH 删掉 `C:\msys64\ucrt64\bin` 即可。

需要知道的几点：

- **已经打开的程序**（GoLand、VS Code、终端）用的还是启动时的旧环境，要重启才能看到新的 PATH。
- `C:\usr\local\bin` 里除了旧 gcc，还有一批同样古老的工具，例如 `perl`、`gawk`、`make`、`cvs`、`less`。移出 PATH 后，它们在 cmd 和 PowerShell 里不再能按名字直接调用。Git Bash 不受影响，它自带的同名工具本来就排在前面。如果有脚本依赖这些老工具，把该目录加回 PATH 即可。
- 以后给 MSYS2 加包用 `pacman -S 包名`，升级用 `pacman -Syu`。MSYS2 不支持只升级一部分包，所以装新包之前先做一次 `-Syu`。

### 另外两条途径：Docker 与 WSL（也已配置好）

日常用上面的原生方式就够了。下面两条途径也已配好并验证过，适合想在 Linux 环境里再跑一遍测试的情况。

**Docker**。镜像 `golang:1.27` 已拉取到本地（Go 1.27.5，自带 gcc）。在仓库根目录运行：

```bash
# Git Bash
MSYS_NO_PATHCONV=1 docker run --rm -e GOPROXY=https://goproxy.cn,direct -v /e/Go/godemo:/src -v godemo-gomod:/go/pkg/mod -v godemo-gocache:/root/.cache/go-build -w /src golang:1.27 go test -race ./...
```

```powershell
# PowerShell
docker run --rm -e GOPROXY=https://goproxy.cn,direct -v E:\Go\godemo:/src -v godemo-gomod:/go/pkg/mod -v godemo-gocache:/root/.cache/go-build -w /src golang:1.27 go test -race ./...
```

| 部分 | 作用 |
|---|---|
| `MSYS_NO_PATHCONV=1` | 只有 Git Bash 需要：不让它把 `/src` 这样的路径改写成 Windows 路径 |
| `-e GOPROXY=...` | 容器内使用国内的模块代理 |
| `-v ...:/src` | 把仓库挂载到容器的 `/src` |
| `-v godemo-gomod:/go/pkg/mod` | 模块缓存卷，避免每次重新下载依赖 |
| `-v godemo-gocache:/root/.cache/go-build` | 编译缓存卷，第二次运行从约 7 秒降到约 3 秒 |
| `-w /src` 与 `go test -race ./...` | 工作目录和要执行的命令 |

说明：

- 本机直连 Docker Hub 会超时。镜像是从 `docker.1ms.run` 拉取后用 `docker tag` 改名为 `golang:1.27` 的，之后运行不再需要联网。
- 挂载的是 Windows 目录，文件读写比容器内部慢。竞态报告里的路径是 `/src/...`。

**WSL**。`Ubuntu-24.04` 里已安装 Go 1.27.4（在 `/usr/local/go`，通过 `/usr/local/bin/go` 对所有用户可用），模块代理已设为 `goproxy.cn`。两种用法：

```bash
# 方式一：先进入 WSL
wsl -d Ubuntu-24.04
cd /mnt/e/Go/godemo
go test -race ./...
```

```powershell
# 方式二：在 PowerShell 里一条命令完成
wsl -d Ubuntu-24.04 --cd /mnt/e/Go/godemo -- go test -race ./...
```

说明：

- `/mnt/e` 是跨系统访问 Windows 磁盘，比 WSL 内部的文件系统慢。编译缓存和模块缓存都在 WSL 的用户目录里，所以只有第一次慢。
- WSL 的默认用户是 `pql`，`go env -w` 写入的配置属于这个用户。

### 可选安装

- **golangci-lint**：聚合多种检查器，安装方式见[官方文档](https://golangci-lint.run/welcome/install/)。
- **air**（热重载）：`go install github.com/air-verse/air@latest`。
- **buf**（protobuf 工具）：阶段 7 使用，安装方式见 [buf 文档](https://buf.build/docs/installation/)。

## 约定

**Go**

- 一个目录只能有一个 `main` 函数，所以每个可运行示例各占一个子目录，如 `go/hello/main.go`。
- 练习写成 `go/exNN-名称/main.go`，测试文件与被测代码同目录，命名为 `*_test.go`。
- 新增依赖后执行 `go mod tidy`。
- 提交前 `gofmt -l .` 必须无输出。

**Python**

- 文件名带阶段前缀，如 `s03_workers.py`，测试文件为 `test_s03_workers.py`。**原因**：pytest 默认按文件名识别模块，不同目录下同名的模块会冲突，所以整个仓库里 Python 文件名必须唯一。
- 新增依赖用 `uv add 包名`，它会同时更新 `pyproject.toml` 和 `uv.lock`。
- Starlette 1.11 起，测试客户端改用 httpx2（API 与 httpx 基本一致），本仓库已采用。
- 这个版本的 ruff 会**连同 Markdown 文件里的 Python 代码块**一起做 lint 和格式化，所以文档里的片段也要符合规范。执行 `uv run ruff format .` 会同时修正它们。

**文档**

- 各阶段 `README.md` 里的代码按下面三档对待：
  - **已在本机编译或运行通过**：阶段 1 的全部示例；Go 1.22–1.27 版本相关的标准库片段；Gin、Chi、FastAPI、Flask、Django REST Framework 的片段；JWT、go-redis、GORM、`database/sql` 的片段。
  - **未在本机运行**：gRPC（需要 buf）、Dockerfile 和 compose（需要 Docker）这类依赖外部工具的片段。它们按官方文档的当前写法编写，动手时以官方文档为准。
  - **示意性片段**：只展示模式、省略了上下文的代码（例如 `// ...`）。
- 文档里引用的旧教程位置 `E:\Go\go-learning-demo` 和 `E:\Go\ch09_project` 是你已有的练习材料，可作为各阶段的额外练习。

## 常用命令

| 操作 | Go | Python |
|---|---|---|
| 运行 | `go run ./目录` | `uv run python 文件.py` |
| 运行一个测试 | `go test -run 名字 -v ./目录` | `uv run pytest -k 名字 -v` |
| 运行全部测试 | `go test ./...` | `uv run pytest` |
| 格式化 | `gofmt -w .` | `uv run ruff format .` |
| 静态检查 | `go vet ./...` | `uv run ruff check .`，`uv run mypy 文件` |
| 添加依赖 | `go get 路径`，再 `go mod tidy` | `uv add 包名` |
| 查文档 | `go doc 包.符号` | `help(对象)` |

## 关于版本控制

这个目录还没有执行 `git init`。`.gitignore` 已经准备好（忽略 `.venv`、构建产物、IDE 配置等），需要时执行 `git init` 并提交即可。

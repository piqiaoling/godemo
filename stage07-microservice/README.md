# 阶段 7：微服务与云原生

> 预计 4 天，每天约 3 小时。代码写在 [`go/`](go/) 和 [`py/`](py/)。
> 本阶段结束时完成里程碑 M5：服务接入数据库、Redis、JWT，打成镜像并用 `docker compose` 跑起来。

## 学完能做到

- 定义 protobuf，用 gRPC 写服务端和客户端，包括流式接口、拦截器、超时与错误码。
- 让 Go 服务和 Python 服务通过 gRPC 互相调用。
- 了解 Kitex、Hertz、go-zero、Kratos 的定位和适用场景。
- 说清服务治理的基本手段：超时、重试、熔断、限流、服务发现、幂等。
- 给服务加上日志、指标、链路追踪。
- 写出多阶段的 Dockerfile，用 `docker compose` 编排，看懂基本的 K8s 清单。

---

## 第一部分：Go 知识点

### 7.1 什么时候需要微服务

- **先写单体，再按需拆分**。Go 的编译速度和包机制很适合在单体里用 `internal/` 目录保持清晰的边界。
- 拆分的信号：不同模块的发布节奏、扩容需求、团队归属明显不同。
- **进程内调用变成网络调用**之后，多出一整类问题：对端变慢或不可用、消息丢失或重复、版本不一致。这一章的内容大多在应对这些。
- Go 适合微服务的原因：单个静态二进制，镜像小；内存占用低，同样的机器能跑更多实例；goroutine 让高并发下的编程模型保持简单。

### 7.2 gRPC

**第一步：写 protobuf 定义。**

```protobuf
syntax = "proto3";

package todo.v1;

option go_package = "myapp/gen/todo/v1;todov1";

import "google/protobuf/timestamp.proto";

enum Status {
  STATUS_UNSPECIFIED = 0; // 枚举的第一个值必须是 0，作为默认值
  STATUS_TODO = 1;
  STATUS_DONE = 2;
}

message Task {
  int64 id = 1;                        // 每个字段有固定的编号，编号一旦使用就不能改
  string title = 2;
  Status status = 3;
  google.protobuf.Timestamp created_at = 4;
}

message CreateTaskRequest { string title = 1; }
message CreateTaskResponse { Task task = 1; }
message ListTasksRequest { int32 limit = 1; }

service TaskService {
  rpc CreateTask(CreateTaskRequest) returns (CreateTaskResponse); // 一元调用
  rpc ListTasks(ListTasksRequest) returns (stream Task);           // 服务端流
}
```

- **字段编号**是线上数据的真实标识。改名不影响兼容性，改编号或改类型会破坏兼容性。
- **删除字段**后要把编号放进 `reserved`，防止将来被复用。
- **新增字段**是安全的：旧客户端会忽略新字段，新客户端读到缺省值。
- 四种调用方式：一元、服务端流、客户端流、双向流，由 `stream` 关键字的位置决定。

**第二步：生成代码。** 推荐用 [buf](https://buf.build/)，一个工具完成语法检查、兼容性检查和代码生成：

```yaml
# buf.gen.yaml
version: v2
plugins:
  - local: protoc-gen-go        # 生成消息类型
    out: gen
    opt: paths=source_relative
  - local: protoc-gen-go-grpc   # 生成服务端和客户端的桩代码
    out: gen
    opt: paths=source_relative
```

`buf breaking` 可以在代码评审时检查改动是否破坏了线上的兼容性。

**第三步：实现服务端。**

```go
type server struct {
	pb.UnimplementedTaskServiceServer // 嵌入它，没有实现的方法会返回 Unimplemented
	svc *service.TaskService
}

func (s *server) CreateTask(ctx context.Context, req *pb.CreateTaskRequest) (*pb.CreateTaskResponse, error) {
	if req.GetTitle() == "" {
		return nil, status.Error(codes.InvalidArgument, "title is required")
	}
	task, err := s.svc.Create(ctx, req.GetTitle())
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error") // 内部细节只写日志
	}
	return &pb.CreateTaskResponse{Task: task}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(authInterceptor, loggingInterceptor), // 相当于 HTTP 的中间件
		grpc.MaxRecvMsgSize(4<<20),                                      // 限制请求体 4MB
	)
	pb.RegisterTaskServiceServer(grpcServer, &server{svc: service.New()})
	reflection.Register(grpcServer) // 让 grpcurl 和 Postman 能直接发现并调试接口
	log.Fatal(grpcServer.Serve(lis))
}
```

**第四步：调用。**

```go
conn, err := grpc.NewClient("localhost:50051",
	grpc.WithTransportCredentials(insecure.NewCredentials())) // 生产环境用 TLS
if err != nil {
	return err
}
defer conn.Close()
client := pb.NewTaskServiceClient(conn)

ctx, cancel := context.WithTimeout(ctx, 2*time.Second) // 超时通过 context 传递
defer cancel()

resp, err := client.CreateTask(ctx, &pb.CreateTaskRequest{Title: "learn go"})
if st, ok := status.FromError(err); ok && st.Code() == codes.InvalidArgument {
	// 调用方的错误是 status 类型，用错误码判断
}
```

要点：

- **错误用 `status` 表示**：服务端 `status.Error(codes.Xxx, msg)`，客户端用 `status.Code(err)` 取错误码。错误码对应 HTTP 状态码（`NotFound` 对应 404，`InvalidArgument` 对应 400）。
- **拦截器**（interceptor）相当于中间件，分一元和流式、服务端和客户端四种。日志、认证、恢复、指标都在这里做。
- **`grpc.NewClient` 是当前的写法**，取代了旧的 `grpc.Dial`。它是惰性连接的，所以不会因为对端没启动而报错。
- **metadata** 相当于 HTTP 的请求头：`metadata.AppendToOutgoingContext(ctx, "key", "value")`。
- **deadline 沿调用链传递**：上游给下游的时间不会超过自己剩余的时间。
- **超时时间的设置**要逐层递减，最外层最长。
- **同时提供 REST 接口**：用 grpc-gateway 或 Connect，根据同一个 proto 文件生成 HTTP 的反向代理。
- **调试**：`grpcurl -plaintext localhost:50051 list`，需要服务端注册了 reflection。

对照 ASP.NET Core：`.proto` 文件直接放进项目，编译时自动生成 C# 代码，服务端继承生成的基类，体验更自动化；Go 需要自己配置生成工具，但生成的是普通 Go 代码，更透明。

### 7.3 Thrift、Kitex 与 Hertz

这是字节跳动开源的 CloudWeGo 生态，国内很多公司在用。本机已经装了 `kitex`、`hz`、`thriftgo` 三个工具。

- **Thrift** 是另一种接口描述语言，地位和 protobuf 相同。Kitex 默认使用 Thrift，也支持 protobuf。
- **Kitex** 是 RPC 框架：代码生成、高性能网络库、连接池、泛化调用、超时、重试、负载均衡、熔断限流，服务发现通过扩展接入 etcd、consul、nacos。
- **Hertz** 是 HTTP 框架，定位类似 Gin，强调高性能和可扩展。
- **`hz`** 是 Hertz 的代码生成工具：写好 IDL 后由它生成路由和分层骨架，通常包含 `biz/handler`、`biz/service`、`biz/dal`、`biz/router`、`idl` 几个目录。

工作流程：

1. 在 `idl/` 下写 Thrift 或 protobuf 文件。
2. 用 `hz` 生成 Hertz 项目骨架，在 handler 和 service 里填业务逻辑。
3. 需要内部 RPC 时，用 `kitex` 工具根据 IDL 生成客户端和服务端代码。

`E:\Go\ch09_project` 就是一个 Hertz 加 Kitex 的分层示例，可以对照着读。具体命令行参数以 [CloudWeGo 文档](https://www.cloudwego.io/zh/docs/) 为准。

### 7.4 微服务框架：go-zero 与 Kratos

| | go-zero | Kratos |
|---|---|---|
| 出品方 | 社区 | B 站 |
| 接口定义 | 自己的 API 格式或 protobuf | protobuf |
| 协议 | HTTP、gRPC | HTTP、gRPC，同一份定义两种协议 |
| 代码生成 | goctl，生成 API、RPC、模型代码 | kratos 工具 |
| 内置能力 | 服务发现、负载均衡、熔断、限流、自适应降载、缓存、日志、追踪 | 传输层抽象、中间件、依赖注入（wire）、服务发现、配置、日志 |
| 风格 | 开箱即用的全家桶，约定多 | 更像一套可以自由组合的库 |
| 文档 | [go-zero.dev](https://go-zero.dev/getting-started/) | [go-kratos.dev](https://go-kratos.dev/docs/) |

**怎么选**：

- **最常见的做法**是 Gin 加上按需选择的库，自己组装。小团队和中小规模的服务这样最省事，也没有框架绑定。
- 需要成体系的服务治理、并且团队愿意接受框架的约定时，选 go-zero 或 Kratos。
- 在字节系技术栈里，用 Hertz 加 Kitex。
- Go kit 和 go-micro 是早期的框架，新项目已经较少采用。

### 7.5 服务治理

| 手段 | 问题 | 做法 |
|---|---|---|
| 服务发现 | 不知道对端的地址 | DNS、etcd、Consul、Nacos，或直接用 K8s 的 Service |
| 超时 | 对端慢，拖垮自己 | 每一跳都设超时，并沿 context 向下传递 |
| 重试 | 偶发失败 | 只重试幂等操作，指数退避加随机抖动，设重试次数上限 |
| 熔断 | 对端持续故障 | 关闭、打开、半开三种状态，用 `sony/gobreaker` 或 sentinel-golang |
| 限流 | 流量过大 | 令牌桶、滑动窗口 |
| 隔离 | 一个下游拖垮所有请求 | 给每个下游单独的 goroutine 池或连接池 |
| 幂等 | 请求被重复执行 | 幂等键加去重表 |
| 分布式事务 | 跨服务的数据一致性 | Saga、outbox 模式、最终一致性；不用两阶段提交 |

还有几个基础设施层的组件：**API 网关**负责路由、认证、限流；**配置中心**集中管理配置。

这一部分建议先理解概念，在练习里亲手实现超时、重试、熔断各一次。

### 7.6 可观测性

三个支柱：

| 支柱 | 回答的问题 | 工具 |
|---|---|---|
| 日志 | 发生了什么 | `slog` 输出 JSON，集中采集 |
| 指标 | 系统的健康和负载趋势 | Prometheus |
| 链路追踪 | 一个请求经过了哪些服务、各用了多久 | OpenTelemetry、Jaeger |

**指标**用 `prometheus/client_golang`：

```go
var requests = prometheus.NewCounterVec(
	prometheus.CounterOpts{Name: "http_requests_total"},
	[]string{"method", "path", "status"},
)

func init() { prometheus.MustRegister(requests) }

// 在中间件里计数
requests.WithLabelValues(r.Method, r.URL.Path, "200").Inc()

// 暴露给 Prometheus 抓取
http.Handle("/metrics", promhttp.Handler())
```

- 三种指标类型：**Counter** 只增不减，**Gauge** 可增可减（如当前连接数），**Histogram** 统计分布（如耗时）。
- 服务最基础的指标是 RED：请求速率、错误率、耗时。
- **路径标签要用路由模板**（`/users/{id}`）而不是真实路径，否则标签基数会爆炸。

**链路追踪**用 OpenTelemetry：给 HTTP 和 gRPC 加上 otelhttp、otelgrpc 中间件，trace id 会自动通过请求头 `traceparent` 在服务之间传播。把 trace id 写进日志，就能从一条日志跳到对应的链路。

**性能剖析**用 pprof，详见阶段 9。

### 7.7 容器化与部署

**多阶段构建的 Dockerfile**：

```dockerfile
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download          # 先只拷依赖清单，代码变动时不用重新下载
COPY . .
# CGO_ENABLED=0 得到完全静态的二进制，不依赖任何系统库
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /app ./cmd/server

FROM gcr.io/distroless/static-debian12   # 不含 shell 和包管理器的最小基础镜像
COPY --from=build /app /app
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app"]
```

要点：

- 镜像通常只有十几 MB。
- **以非 root 用户运行**。
- 配置通过**环境变量**注入。
- 监听 `0.0.0.0`，不是 `127.0.0.1`。
- **日志打到标准输出**，由容器平台收集。
- 收到 SIGTERM 时**优雅退出**（阶段 3）。
- 提供 `/healthz` 供探针使用。
- 用 `.dockerignore` 排除 `.git`、本地构建产物等。
- 基础镜像的拉取速度取决于网络。本机直连 Docker Hub 会超时，实测可用的加速写法是先从 `docker.1ms.run` 拉取，再改回原名：`docker pull docker.1ms.run/library/golang:1.27`，然后 `docker tag docker.1ms.run/library/golang:1.27 golang:1.27`。其他镜像同理，能否拉取以实际为准。

**docker compose** 把应用、数据库、Redis、Prometheus 编排在一起，一条 `docker compose up` 就能在本地跑起整套环境。

**Kubernetes 基础**，需要看懂并会改这几类清单：

| 资源 | 作用 |
|---|---|
| Deployment | 声明需要的副本数和滚动更新策略 |
| Service | 给一组 Pod 一个稳定的访问地址，也就是服务发现 |
| ConfigMap、Secret | 配置和密钥，以环境变量或文件的形式挂进容器 |
| Ingress 或 Gateway API | 把外部 HTTP 流量路由到服务 |
| readinessProbe、livenessProbe | 就绪探针控制是否接收流量，存活探针决定是否重启 |
| resources | CPU 和内存的请求与限制，影响调度和自动扩缩 |
| HPA | 按 CPU 或自定义指标自动扩缩副本数 |

Go 1.25 起，`GOMAXPROCS` 会感知容器的 CPU 限额，不再需要手动设置。

**CI / CD** 的典型流水线：lint → test → build → 推送镜像 → 部署。版本号通过 `-ldflags "-X main.version=..."` 注入。

---

## 第二部分：Python 对照

### P7.1 部署 FastAPI

```bash
uv run uvicorn main:app --host 0.0.0.0 --port 8000 --workers 4   # 多进程
```

- **worker 是独立的进程**。并发能力基本由 worker 数量决定，一般取 CPU 核数的 1 到 2 倍。每个 worker 占用几十到几百 MB 内存。
- Linux 生产环境常用 gunicorn 管理 uvicorn worker，Windows 上用 waitress。
- **进程之间不共享内存**。缓存、计数器、内存里的会话都要放到 Redis 等外部存储。
- 事件循环是单线程的，所以每个 worker 内部仍然不能有阻塞调用。

**Dockerfile**：

```dockerfile
FROM python:3.12-slim
COPY --from=ghcr.io/astral-sh/uv:latest /uv /uvx /bin/
WORKDIR /app
COPY pyproject.toml uv.lock ./
RUN uv sync --frozen --no-dev --no-install-project   # 先装依赖，利用缓存
COPY . .
ENV PATH="/app/.venv/bin:$PATH"
EXPOSE 8000
CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8000"]
```

与 Go 的 Dockerfile 对比：Go 的最终镜像里只有一个可执行文件；Python 的镜像里要有解释器和全部依赖，体积通常大十倍以上。

### P7.2 gRPC

Python 用 `grpcio`（运行时）和 `grpcio-tools`（生成代码），也可以直接用 buf 生成 Python 代码。**两边的服务共用同一份 proto 文件**，所以 Go 的客户端可以调用 Python 的服务，反过来也一样。这正是"Go 做网关、Python 做 AI 服务"这类组合的基础。

生成的 Python 代码里，服务端继承 `TaskServiceServicer`，方法名与 proto 里一致；客户端用 `TaskServiceStub(channel)`。

### P7.3 可观测性

- **指标**：`prometheus-client` 提供 Counter、Gauge、Histogram，暴露 `/metrics`。
- **链路追踪**：OpenTelemetry Python SDK 有自动插桩，几行配置就能给 FastAPI 和 HTTP 客户端加上追踪。
- **日志**：配置成 JSON 输出，并把 trace id 写进去。

概念与 Go 部分完全相同，区别只在库的名字。

### P7.4 Python 在微服务里的定位

- 适合：AI 模型服务、数据处理、与数据科学工具紧密相关的接口、内部工具。
- 不适合：高并发的网关、延迟敏感的核心链路、需要长连接维持大量连接的服务。
- 扩展方式：增加 worker 数和实例数（水平扩展）；CPU 密集的部分用 NumPy 的向量化或交给 Go 服务。

---

## 练习

### Go

| 编号 | 任务 | 验收标准 |
|---|---|---|
| ex01 | `ex01-grpc/`：定义 proto，用 buf 生成代码，实现 TodoService（一元加服务端流）和客户端 | 带日志和认证拦截器；错误码使用正确；用 grpcurl 调通 |
| ex02 | `ex02-resilience/`：给下游调用加超时、重试、熔断 | 重试只作用于幂等操作，带指数退避；用测试模拟下游持续失败，验证熔断器打开 |
| ex03 | `ex03-observe/`：给阶段 5 或阶段 6 的 HTTP 服务加 `/metrics`、`/healthz`、pprof | 指标包含 RED；路径标签用路由模板 |
| ex04 | `ex04-docker/`：给服务写 Dockerfile、`.dockerignore`，用 compose 编排应用、数据库、Redis | 镜像小于 30MB；非 root 运行；`docker compose up` 后接口可用；Ctrl+C 或 `docker stop` 时优雅退出 |
| ex05 | 可选：用 kind 或 minikube 部署 Deployment 和 Service | 能通过端口转发访问服务 |
| ex06 | 可选：用 `hz` 和 `kitex` 生成一个 Hertz 加 Kitex 的项目 | 对照 `E:\Go\ch09_project` 理解目录结构 |
| ex07 | 可选：分别跑通 go-zero 和 Kratos 的官方入门示例 | 写半页对比笔记：约定、生成代码的风格、内置治理能力 |

**里程碑 M5**（不限时，但要完整）：把阶段 5、6 的服务上线。

- 接入数据库和迁移、Redis 缓存、JWT 认证。
- 带 `/healthz` 和 `/metrics`。
- 打成镜像，用 compose 启动整套环境。
- 用压测工具（`hey`、`wrk`、`k6`）压一个接口，记录每秒请求数和 P99 延迟，并解释瓶颈在哪里。

### Python

| 编号 | 任务 | 验收标准 |
|---|---|---|
| py01 | `py/s07_deploy/`：给 FastAPI 项目写 Dockerfile，并用多 worker 启动 | 镜像能运行；说明为什么多 worker 下内存缓存会失效 |
| py02 | `py/s07_grpc/`：用 Python 实现与 Go 版 ex01 相同的 proto 服务 | Go 客户端调通 Python 服务，Python 客户端调通 Go 服务 |
| py03 | `py/s07_observe/`：给 FastAPI 加 Prometheus 指标和 JSON 日志 | `/metrics` 可访问；日志带 request id |
| py04 | 对照笔记 `py/s07_对比.md` | 对比 Go 与 Python 的部署模型、进程模型、镜像大小 |

---

## 自测

1. protobuf 里哪些改动是兼容的，哪些会破坏兼容性？
2. gRPC 有哪四种调用方式？
3. 服务端和客户端分别怎样表示和判断错误？
4. 为什么建议给 `grpc.NewClient` 之后的每个调用都设超时？
5. `UnimplementedXxxServer` 嵌入的作用是什么？
6. Kitex 和 Hertz 分别是什么？用什么工具生成代码？
7. 重试为什么只能用于幂等操作？
8. 熔断器的三种状态是什么？
9. 什么是 outbox 模式？
10. 可观测性的三个支柱是什么？RED 指什么？
11. Go 的 Dockerfile 里为什么要设 `CGO_ENABLED=0`？`-ldflags "-s -w"` 做了什么？
12. 容器里服务为什么要监听 `0.0.0.0`？
13. K8s 的 readinessProbe 和 livenessProbe 的区别？
14. FastAPI 用 4 个 worker 启动后，一个 worker 里写入的内存缓存，其他 worker 能看到吗？

<details>
<summary>参考答案</summary>

1. 新增字段、改字段名、删除字段（并保留编号）是兼容的；修改字段编号或类型、启用已删除字段的编号会破坏兼容性。
2. 一元、服务端流、客户端流、双向流。
3. 服务端返回 `status.Error(错误码, 信息)`；客户端用 `status.Code(err)` 取错误码。
4. 默认没有超时的话，对端卡住时调用方会永久阻塞。
5. 让结构体自动获得所有方法的默认实现，未实现的方法返回 Unimplemented，编译不会因为缺少方法而失败。
6. Kitex 是 RPC 框架，Hertz 是 HTTP 框架，都属于 CloudWeGo。生成代码分别用 `kitex` 和 `hz` 工具，输入是 Thrift 或 protobuf。
7. 因为请求可能已经被对端执行，只是响应丢了。重试非幂等操作会导致重复执行。
8. 关闭（正常放行）、打开（直接拒绝）、半开（放少量请求试探）。
9. 把要发的消息和业务数据在同一个本地事务里一起写入数据库，再由后台进程投递，保证两者的一致性。
10. 日志、指标、链路追踪。RED 是请求速率、错误率、耗时。
11. 关闭 cgo 得到不依赖系统库的静态可执行文件，可以放进空的基础镜像。`-s -w` 去掉符号表和调试信息，减小体积。
12. 容器有独立的网络命名空间，监听 `127.0.0.1` 时只有容器内部能访问。
13. readiness 表示是否准备好接收流量，失败时被移出负载均衡；liveness 表示进程是否还活着，失败时会被重启。
14. 看不到。worker 是独立的进程，内存不共享，要放到 Redis 等外部存储。

</details>

## 延伸阅读

- [gRPC Go 文档](https://grpc.io/docs/languages/go/quickstart/)、[buf 文档](https://buf.build/docs/)。
- [protobuf 的 API 兼容性规则](https://protobuf.dev/programming-guides/dos-donts/)。
- [CloudWeGo 文档](https://www.cloudwego.io/zh/docs/)、[go-zero 文档](https://go-zero.dev/getting-started/)、[Kratos 文档](https://go-kratos.dev/docs/)。
- [OpenTelemetry Go 文档](https://opentelemetry.io/docs/languages/go/)、[Prometheus Go 客户端文档](https://prometheus.io/docs/guides/go-application/)。
- [Go 官方博客的 "Profile-guided optimization"](https://go.dev/blog/pgo)（可选）。
- [Docker 官方入门教程](https://docs.docker.com/get-started/)、[uv 官方的 Docker 集成说明](https://docs.astral.sh/uv/guides/integration/docker/)。
- [Kubernetes 基础教程](https://kubernetes.io/zh-cn/docs/tutorials/kubernetes-basics/)。
- [uvicorn 部署文档](https://www.uvicorn.org/deployment/)、[gunicorn 文档](https://docs.gunicorn.org/)。
- 下一阶段：[阶段 8 综合实战](../stage08-capstone/README.md)。

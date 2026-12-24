# 阶段 8：综合实战项目

> 预计 7–10 天，每天约 3 小时。本阶段结束时完成里程碑 M6。
> 代码分别放在 `go/taskflow/` 和 `py/taskflow/`（这两个目录需要你在本阶段创建）。

## 项目：TaskFlow，一个任务管理 API

选它的原因：**业务逻辑简单，不会喧宾夺主；技术点齐全，能把前七个阶段串起来**。

同一个项目做两遍，Go 版和 Python 版，接口契约完全相同。做完后你对两种语言的感受会非常具体。

### 功能需求

1. **用户**：注册、登录（返回 JWT）、查看当前用户。
2. **任务**：创建、查询单条、分页列表、更新、删除。任务有标题、描述、状态（待办、进行中、完成）、优先级、截止时间。
3. **标签**：给任务打标签，按标签筛选。这是多对多关系。
4. **统计**：当前用户的今日完成数、逾期数。结果缓存到 Redis。
5. **事件**：任务完成时发出事件，由后台消费者生成通知。这是异步处理。
6. **运维**：健康检查、Prometheus 指标、pprof（Go 版）。
7. **健壮性**：参数校验、统一错误格式、带 request id 的日志、登录接口限流。

### 接口设计（两版共用）

| 方法 | 路径 | 说明 | 认证 |
|---|---|---|---|
| POST | `/api/v1/auth/register` | 注册 | 否 |
| POST | `/api/v1/auth/login` | 登录，返回 JWT | 否 |
| GET | `/api/v1/me` | 当前用户 | 是 |
| GET | `/api/v1/tasks` | 列表，`page`、`page_size`、`status`、`tag`、`sort` | 是 |
| POST | `/api/v1/tasks` | 创建 | 是 |
| GET | `/api/v1/tasks/{id}` | 详情 | 是 |
| PATCH | `/api/v1/tasks/{id}` | 部分更新 | 是 |
| DELETE | `/api/v1/tasks/{id}` | 删除 | 是 |
| GET | `/api/v1/stats` | 统计 | 是 |
| GET | `/healthz` | 健康检查 | 否 |
| GET | `/metrics` | 指标 | 否 |

统一约定：

- 错误响应的格式：`{"code": "NOT_FOUND", "message": "任务不存在"}`。
- 列表响应的格式：`{"items": [...], "total": 100, "page": 1, "page_size": 20}`。
- 用户只能看到和操作自己的任务。

### 技术栈

| 层 | Go 版 | Python 版 |
|---|---|---|
| Web 框架 | Gin | FastAPI |
| 参数校验 | `binding` 标签 | Pydantic |
| 数据库 | PostgreSQL（推荐），或 SQLite | 同左 |
| 数据访问 | GORM（或 sqlc） | SQLAlchemy 2.0 |
| 迁移 | golang-migrate | Alembic |
| 缓存 | go-redis v9 | redis-py |
| 异步任务 | channel 加 goroutine，或 Redis Stream | Celery |
| 认证 | golang-jwt v5 加 bcrypt | pyjwt（需 `uv add pyjwt`） |
| 配置 | envconfig | pydantic-settings |
| 日志 | `log/slog` JSON | `logging` JSON |
| 测试 | `testing` 加 `httptest` | pytest 加 `TestClient` |
| 文档 | swaggo（可选） | 自动 |
| 部署 | Dockerfile 加 compose | Dockerfile 加 compose |
| 指标 | prometheus client_golang | prometheus-client |

关于数据库：推荐用 PostgreSQL 或 MySQL，更贴近生产，在 compose 里启动即可。如果本机没有 Docker，SQLite 也可以，Go 版用纯 Go 的 `modernc.org/sqlite`。

### 目录结构

**Go 版**：

```
go/taskflow/
├── cmd/server/main.go        # 读配置、组装依赖、启动、优雅退出
├── internal/
│   ├── config/               # 配置 struct
│   ├── apperr/               # AppError 和业务错误码
│   ├── dto/                  # 请求和响应模型
│   ├── handler/              # HTTP 处理函数、路由注册
│   ├── middleware/           # 认证、request id、日志、限流、错误处理
│   ├── service/              # 业务逻辑，定义仓储接口，发出领域事件
│   ├── repository/           # 数据访问
│   ├── model/                # 数据库模型
│   ├── auth/                 # JWT 签发与解析
│   └── events/               # 事件分发与后台消费者
├── migrations/
├── api/openapi.yaml
├── Dockerfile
└── docker-compose.yml
```

**Python 版**：

```
py/taskflow/
├── app/
│   ├── main.py               # 创建 app、注册路由、生命周期
│   ├── config.py             # pydantic-settings
│   ├── deps.py               # 数据库会话、当前用户
│   ├── models.py             # SQLAlchemy 模型
│   ├── schemas.py            # Pydantic 模型
│   ├── errors.py             # 统一异常与处理器
│   ├── routers/              # auth、tasks、stats
│   ├── services/
│   ├── repositories/
│   └── workers/              # Celery 任务
├── migrations/               # Alembic
├── tests/
├── Dockerfile
└── docker-compose.yml
```

### 开发顺序

建议**先完整做出 Go 版**（约 5 天，新语言需要专注），**再做 Python 版**（约 3 天，接口契约相同，可以专心体会差异）。

| 天 | Go 版 | 要点 |
|---|---|---|
| 第 1 天 | 脚手架：配置、日志、健康检查、Dockerfile | 先让空壳跑起来，compose 能启动 |
| 第 2 天 | 数据模型、迁移、仓储层 | 仓储层先写测试 |
| 第 3 天 | 任务的增删改查 | dto、handler、service、repository 四层打通；统一错误；每个接口的 `httptest` 测试 |
| 第 4 天 | 注册、登录、JWT 中间件 | 权限检查：只能操作自己的任务 |
| 第 5 天 | 分页、筛选、排序、标签 | 多对多；检查有没有 N+1 查询 |
| 第 6 天 | Redis 缓存统计、限流 | 缓存失效策略；`singleflight` |
| 第 7 天 | 事件与后台消费者 | 优雅退出时等待消费者处理完 |
| 第 8 天 | 指标、pprof、压测 | 找一个瓶颈并优化，记录前后数据 |
| 第 9 天 | 补测试、重构 | 覆盖率达标；处理积压的"待改进" |
| 第 10 天 | Python 版 | 按相同顺序，可以更快 |
| 第 11 天 | 两版联调、复盘 | 跑同一组契约测试；写复盘 |

时间紧可以压缩到 7 天：Go 版 4 天，Python 版 2 天，复盘 1 天。

### 完成标准

- [ ] 所有接口的行为与"接口设计"一致。
- [ ] 两版通过**同一组契约测试**：相同的请求得到相同的状态码和响应结构。
- [ ] service 层的单元测试覆盖主要分支；每个接口至少有两个 HTTP 层测试（成功和失败）。
- [ ] 错误格式统一；每条日志都带 request id。
- [ ] 优雅退出；Go 版没有 goroutine 泄漏，用 `runtime.NumGoroutine()` 前后对比验证。
- [ ] `docker compose up` 一键启动整套环境。
- [ ] 有一份压测报告：一个接口的每秒请求数、P50、P99 延迟，Go 版与 Python 版对比。
- [ ] README 写清楚怎么运行、架构图、主要的取舍。

### 需要自己做的设计决策

这些没有标准答案，做决定之前先想一想，做完之后再回头看：

1. **PATCH 的部分更新**：怎么区分"这个字段没有传"和"传了 null"？提示：指针字段，`json.RawMessage`，或者 map。
2. **统计的缓存**：什么时候失效？写操作后主动删除，还是只靠过期时间？
3. **事件的可靠性**：进程内的 channel 在进程崩溃时会丢事件。如果要求不丢，怎么改？（outbox 模式）
4. **删除**：软删除还是硬删除？软删除后唯一索引怎么处理？
5. **标签**：多对多怎么建模？"按标签筛选"的 SQL 怎么写才不会重复？
6. **时间**：截止时间按哪个时区存储和比较？

### 复盘模板

做完后填这张表，这就是你自己的"三语言对照"：

| 维度 | Go | C# / .NET（凭经验） | Python |
|---|---|---|---|
| 代码行数（不含测试） | | | |
| 测试代码行数 | | | |
| 校验的实现方式 | | | |
| 依赖注入 | | | |
| 错误处理 | | | |
| ORM 的使用体验 | | | |
| 启动时间和内存占用 | | | |
| 每秒请求数 / P99 | | | |
| 最顺手的地方 | | | |
| 最别扭的地方 | | | |
| 适合的场景 | | | |

### 可选拓展

- 用 SSE 或 WebSocket 推送实时通知。
- 把"生成通知"拆成独立的 Python gRPC 服务，由 Go 服务调用，练习跨语言调用。
- 加上 OpenTelemetry 链路追踪。
- 部署到 kind 或 minikube。
- 多实例部署时，限流和缓存怎么保持一致。

### 提交前检查

- `gofmt -l .` 无输出，`go vet ./...` 无报错，`go test ./...` 全部通过。
- `uv run ruff check .`、`uv run ruff format --check .`、`uv run mypy app` 全部通过，`uv run pytest` 全部通过。
- 两版的 README 都能照着从零跑起来。

### 延伸阅读

- 回顾 [学习计划](../docs/00-学习计划.md) 的里程碑表和 [对照速查](../docs/01-Go与.NET对照速查.md)。
- 做完项目后进入 [阶段 9 进阶](../stage09-advanced/README.md)。

# TaskFlow Go 版

按阶段 8 契约实现的任务管理 API，接口定义见 `api/openapi.yaml`，两版共用的契约测试见 `../../contract/run_contract.py`。

## 启动

```powershell
$env:ADDR=":8080"
$env:JWT_SECRET="your-secret-at-least-32-bytes"
$env:DB_DSN="file:taskflow.db"
go run ./stage08-capstone/go/taskflow/cmd/server
```

- 认证：`POST /api/v1/auth/register`、`POST /api/v1/auth/login`（返回 JWT），业务路由需 `Authorization: Bearer <token>`
- 任务：`GET/POST /api/v1/tasks`、`GET/PATCH/DELETE /api/v1/tasks/{id}`，支持 `status`、`tag`、`sort`、`page`、`page_size`
- 统计：`GET /api/v1/stats`（今日完成数与逾期数，5 秒缓存 + 写后失效）
- 运维：`/healthz`、`/readyz`、`/metrics`、`/debug/pprof/`

## 目录结构

```
cmd/server/          入口与优雅关闭
internal/config/     环境变量配置
internal/apperr/     统一错误码
internal/dto/        请求响应结构
internal/model/      领域模型
internal/auth/       bcrypt + JWT(HS256)
internal/repository/ database/sql + modernc.org/sqlite（纯 Go，无 cgo）
internal/service/    业务逻辑 + 统计缓存 + 事件发布
internal/events/     channel 事件总线与后台通知消费者
internal/middleware/ request id / JSON 日志 / 认证 / 登录限流 / 错误处理
internal/handler/    Gin 路由与 Prometheus 指标
migrations/          建表 SQL
```

## 测试

```powershell
go test ./stage08-capstone/go/...
go test -race ./stage08-capstone/go/...
```

## 取舍

- 用 `database/sql` 而非 GORM：标签关联与筛选 SQL 显式可控，且避免 cgo；复杂查询或需要自动迁移时可换 GORM + golang-migrate。
- 事件总线是进程内 channel：简单、无外部依赖，但进程重启会丢失未处理事件；跨实例可靠投递应换成 Redis Streams / Kafka。
- 限流与统计缓存都是进程内实现：多实例需迁移到 Redis 并做失效广播。

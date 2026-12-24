# TaskFlow Python 版

与 Go 版共用 `api/openapi.yaml` 接口契约，可用 `../../contract/run_contract.py` 对任意一版执行同一组断言。

## 启动

```powershell
$env:PYTHONPATH="e:\Go\godemo\stage08-capstone\py"
$env:TASKFLOW_JWT_SECRET="your-secret-at-least-48-bytes"
$env:TASKFLOW_DB_URL="sqlite:////app/data/taskflow.db"
uv run uvicorn taskflow.app.main:app --host 0.0.0.0 --port 8080 --workers 4
```

默认 `TASKFLOW_DB_URL=sqlite://`（内存库，便于开发测试）；多 worker 部署必须指向文件数据库或 PostgreSQL。

## 目录结构

```
app/config.py         pydantic-settings 配置
app/models.py         SQLAlchemy 2.0 模型与多对多关联表
app/schemas.py        Pydantic 请求响应模型与严格类型注解
app/errors.py         统一错误码与异常处理器
app/auth.py           bcrypt + PyJWT(HS256)
app/deps.py           FastAPI 依赖注入（服务与当前用户）
app/repository.py     数据访问层，显式事务边界
app/service.py        业务逻辑、统计缓存与领域事件发布
app/events.py         后台通知消费者（threading.Queue）
app/main.py           组装依赖 / request id / JSON 日志 / Prometheus 指标 / lifespan
app/routers/          auth、tasks、stats 路由
app/workers/          事件消费者实现
migrations/           Alembic 迁移
tests/                契约测试
```

## 测试与类型检查

```powershell
uv run pytest -q stage08-capstone/py
uv run ruff check stage08-capstone/py
uv run mypy --strict stage08-capstone/py/taskflow
```

## 取舍

- SQLAlchemy 2.0 的 `selectinload` 一次加载任务与标签，避免 N+1；`model_fields_set` 区分 PATCH 中"未传"与"显式传 null"。
- 登录限流与统计缓存为进程内实现：多 worker 下每个进程独立计数，生产应换成 Redis。
- 事件总线为进程内队列：简单可靠但仅限单进程，跨实例应使用 Celery / Redis Streams。

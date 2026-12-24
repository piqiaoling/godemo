# Python 框架全景（给 Go / .NET 开发者）

Python 线的总纲。各阶段的具体代码在对应阶段的 `README.md` 里，这里回答三个问题：Python 适合做什么、有哪些框架、它们和熟悉的 .NET / Go 概念怎么对应。

## 1. 先摆正 Python 的位置

| 维度 | Python 的实际情况 | 对你的影响 |
|---|---|---|
| 运行方式 | 解释执行字节码，启动快但没有编译期优化 | 没有编译期类型检查，类型错误要到运行时才暴露 |
| 类型系统 | 动态类型，注解可选 | 工程项目靠 Pydantic 做运行时校验，靠 mypy 做静态检查 |
| 性能 | CPU 密集任务通常比 Go、C# 慢一个数量级以上 | 计算密集的部分用 C 扩展（NumPy）或交给 Go 服务 |
| 并发 | GIL 使多线程无法并行执行字节码；IO 密集用 asyncio | 并发模型比 Go 更接近 C# 的 async/await |
| 依赖 | 全局 site-packages 会互相污染 | 每个项目一个虚拟环境（venv） |
| 强项 | AI 与数据、脚本、自动化、内部工具、中小流量的 API | 适合做"胶水"和原型，而不是高性能中间件 |

经验法则：**IO 密集的 API，Python 的吞吐量够用；CPU 密集的逻辑，换成 Go 或 C#**。两者用 HTTP 或 gRPC 拼在一起，是业界常见的组合。

本机 Python 线已安装的版本（`uv sync` 时解析，仅供参考）：

| 包 | 版本 | 用途 |
|---|---|---|
| fastapi / starlette | 0.168.4 / 1.11.2 | Web 框架及其底座 |
| pydantic / pydantic-settings | 2.14.4 / 2.16.4 | 数据校验、配置 |
| sqlalchemy / alembic | 2.1.10 / 1.20.1 | ORM、迁移 |
| flask | 3.1.3 | 微框架 |
| django / djangorestframework | 6.1.4 / 3.18.3 | 全功能框架及其 REST 扩展 |
| celery / redis | 5.7.0 / 8.2.1 | 任务队列、Redis 客户端 |
| uvicorn | 0.58.0 | ASGI 服务器 |
| httpx2 | 2.18.1 | HTTP 客户端，测试也用它 |
| pytest / pytest-asyncio | 9.2.0 / 1.5.0 | 测试 |
| ruff / mypy | 0.17.8 / 2.5.0 | lint 加格式化、类型检查 |

## 2. 先理解 WSGI 和 ASGI

这是 Python Web 框架与 .NET、Go 最大的结构差异。.NET 和 Go 的 Web 服务器与应用之间只有一种约定，Python 有两代：

| | WSGI | ASGI |
|---|---|---|
| 出现时间 | 2003 | 2019 |
| 调用方式 | 同步：一个请求占一个线程或进程 | 异步：基于 asyncio 协程 |
| 长连接、WebSocket | 不支持 | 支持 |
| 常见服务器 | gunicorn、uWSGI、waitress | uvicorn、hypercorn、daphne |
| 框架 | Flask、Django | FastAPI、Starlette；Django 也支持 ASGI 部署 |

对应的类比：

- ASP.NET Core 的 Kestrel 天然异步，相当于只有 ASGI。
- Go 的 `net/http` 为每个请求起一个 goroutine，写起来像同步代码，但没有线程开销，这是 Go 独有的优势。
- Flask 或 Django 部署在 WSGI 服务器上时，**并发能力取决于 worker 数量**，这一点更像老式的 IIS 线程池。

## 3. 框架全景

| 框架 | 接口 | 定位 | 特点 | 最接近的 .NET / Go 对应物 |
|---|---|---|---|---|
| **FastAPI** | ASGI | 现代 API 框架 | 类型注解驱动；Pydantic 校验；自动生成 OpenAPI；`Depends` 依赖注入；原生异步 | ASP.NET Core Minimal API |
| Starlette | ASGI | 底层工具包 | 路由、中间件、`TestClient`。FastAPI 建立在它之上 | 相当于 Gin 之下的 `net/http` |
| **Flask** | WSGI | 微框架 | 极简；Blueprint 组织路由；Jinja2 模板；靠扩展生态补功能 | Express，或不带 EF 的轻量 MVC |
| **Django** | WSGI，支持 ASGI | 全功能框架 | ORM、迁移、Admin 后台、认证、表单、模板、信号，全部内置 | ASP.NET Core MVC + EF Core + Identity + Razor 的合体 |
| Django REST Framework | 基于 Django | REST 层 | Serializer、ViewSet、Router、权限类 | ASP.NET Core Web API |
| Litestar | ASGI | 现代 API 框架 | 风格接近 FastAPI；自带 DTO、依赖注入；序列化基于 msgspec | 同 FastAPI |
| Tornado | 自带事件循环 | 老牌异步框架 | 长连接、WebSocket | 了解即可 |
| aiohttp | 自有协议 | 异步 HTTP 客户端与服务端 | 常作客户端使用 | 了解即可 |

加粗的三个是本计划的学习对象：FastAPI 深入，Flask 和 Django 速览。

## 4. FastAPI（重点）

### 4.1 特点

- **类型注解即契约**：函数签名里写了参数类型，框架就据此解析路径、查询参数、请求体，并做校验。这一点和 ASP.NET Core Minimal API 的思路完全一致。
- **Pydantic 做校验**：请求体用 Pydantic 模型描述，约束写在字段上，错误信息结构化返回（HTTP 422）。
- **自动文档**：根据同一份类型信息生成 OpenAPI，`/docs` 可以直接调试。
- **依赖注入**：`Depends(函数)` 声明依赖，支持嵌套、缓存、`yield` 形式的资源清理。
- **原生异步**：`async def` 路由不占用线程等待 IO。
- **底座是 Starlette**：中间件、WebSocket、后台任务等能力都来自它。

### 4.2 最小示例

```python
from fastapi import Depends, FastAPI, HTTPException
from pydantic import BaseModel, Field
from sqlalchemy import Engine, String, create_engine, select
from sqlalchemy.orm import DeclarativeBase, Mapped, Session, mapped_column


class Base(DeclarativeBase):
    pass


class UserRow(Base):
    __tablename__ = "users"
    id: Mapped[int] = mapped_column(primary_key=True)
    name: Mapped[str] = mapped_column(String(50))


class UserIn(BaseModel):  # 请求体：约等于 Gin 里带 binding 标签的 struct
    name: str = Field(min_length=1, max_length=20)


class UserOut(BaseModel):  # 响应体：决定哪些字段会被返回
    id: int
    name: str


engine = create_engine("sqlite:///./app.db")
Base.metadata.create_all(engine)

app = FastAPI()


def get_session():  # 依赖：约等于 ASP.NET Core 里注册的服务
    with Session(engine) as session:
        yield session


@app.post("/users", response_model=UserOut, status_code=201)
def create_user(body: UserIn, db: Session = Depends(get_session)):
    row = UserRow(name=body.name)
    db.add(row)
    db.commit()
    db.refresh(row)
    return row


@app.get("/users/{user_id}", response_model=UserOut)
def read_user(user_id: int, db: Session = Depends(get_session)):
    row = db.get(UserRow, user_id)
    if row is None:
        raise HTTPException(status_code=404, detail="User not found")
    return row


@app.get("/users", response_model=list[UserOut])
def list_users(limit: int = 5, db: Session = Depends(get_session)):
    return list(db.scalars(select(UserRow).limit(limit)))
```

运行：`uv run uvicorn main:app --reload`，打开 `http://127.0.0.1:8000/docs`。

### 4.3 局限

- 性能上限低：单个 worker 的吞吐量远低于 Go 和 .NET，需要多进程扩展。
- 生态较新，版本迭代快。本机的 Starlette 1.11 已把测试客户端依赖的 httpx 标为弃用，改用 httpx2，所以本仓库直接使用 httpx2。
- 没有内置的 ORM、迁移、后台。这些要自己组合 SQLAlchemy、Alembic 等库，好处是灵活，代价是需要自己做选型。

## 5. Flask 速览

Flask 只提供路由、请求响应对象和少量工具，其余全靠扩展。适合小工具和传统的同步应用。

```python
from flask import Flask, jsonify, request

app = Flask(__name__)


@app.route("/users/<int:user_id>")
def get_user(user_id: int):
    return jsonify({"id": user_id, "name": "Ada"})


@app.route("/users", methods=["POST"])
def create_user():
    data = request.get_json()  # 需要自己校验
    if not data or "name" not in data:
        return jsonify({"error": "name is required"}), 400
    return jsonify(data), 201
```

要点：

- 路由装饰器里用 `<int:user_id>` 声明类型。
- 没有自动校验和序列化，请求体要手动检查。
- 大项目用 Blueprint 拆分路由。
- 运行：`uv run flask --app main run --debug`，生产用 gunicorn（仅 Linux）或 waitress。

## 6. Django 速览

Django 是"大而全"：ORM、迁移、Admin 后台、认证、表单、模板引擎全部内置，并且有固定的项目结构。它最适合内容型网站和管理后台，也就是不需要前后端分离的场景。

常用命令：

```bash
uv run django-admin startproject config .   # 创建项目
uv run python manage.py startapp users     # 创建一个 app（业务模块）
uv run python manage.py makemigrations     # 根据模型生成迁移
uv run python manage.py migrate            # 执行迁移
uv run python manage.py createsuperuser    # 创建后台管理员
uv run python manage.py runserver          # 启动（自带热重载）
```

模型和视图：

```python
# users/models.py
from django.db import models


class User(models.Model):
    name = models.CharField(max_length=50)
    created_at = models.DateTimeField(auto_now_add=True)
```

```python
# users/views.py
from django.http import JsonResponse

from .models import User


def user_list(request):
    return JsonResponse(list(User.objects.values("id", "name")), safe=False)
```

定义模型后，Admin 后台几乎不需要写代码就能获得增删改查界面：

```python
# users/admin.py
from django.contrib import admin

from .models import User

admin.site.register(User)
```

需要 REST API 时，通常在 Django 之上加 Django REST Framework：

```python
from rest_framework import serializers, viewsets

from .models import User


class UserSerializer(serializers.ModelSerializer):
    class Meta:
        model = User
        fields = ["id", "name"]


class UserViewSet(viewsets.ModelViewSet):  # 一行得到整套增删改查
    queryset = User.objects.all()
    serializer_class = UserSerializer
```

## 7. 三个框架对比

| 维度 | FastAPI | Flask | Django |
|---|---|---|---|
| 接口 | ASGI | WSGI | WSGI，支持 ASGI |
| 路由 | 装饰器，路径形参带类型 | 装饰器，`<int:id>` | `urls.py` 集中配置 |
| 请求体校验 | Pydantic，自动 | 手动 | 表单类，或 DRF 的 Serializer |
| 响应序列化 | `response_model` 自动过滤字段 | 手动 `jsonify` | 手动，或 DRF 的 Serializer |
| 依赖注入 | `Depends`，内置 | 无，自己组织 | 无，自己组织 |
| 中间件 | 装饰器或类 | 装饰器 `before_request` 等 | 类，集中配置 |
| 认证授权 | 自己组合（OAuth2、JWT） | 扩展（Flask-Login） | **内置**，用户、组、权限、会话 |
| ORM | 无，通常配 SQLAlchemy | 无 | **内置** |
| 数据库迁移 | 无，通常配 Alembic | 无 | **内置** |
| 后台管理 | 无 | 无 | **内置** |
| 模板 | 无，通常返回 JSON | Jinja2 | 内置模板引擎 |
| 异步 | 原生 | 有限 | 部分支持，逐年补齐 |
| 自动 API 文档 | 有 | 无 | DRF 有 |
| 测试客户端 | `TestClient` | `test_client()` | `Client` |
| 项目结构 | 自由 | 自由 | 固定，约定优于配置 |
| 学习曲线 | 低（对会 C# 的人更低） | 最低 | 中等 |
| 最适合 | 前后端分离的 API、异步服务 | 小工具、简单服务 | 内容网站、管理后台、快速出原型 |

一句话记忆：**Flask 给你砖，Django 给你房子，FastAPI 给你一套现代化的施工图纸。**

## 8. 与 Go 框架的对照

| 概念 | Gin | FastAPI |
|---|---|---|
| 创建应用 | `gin.Default()` | `FastAPI()` |
| 路由 | `r.GET("/users/:id", h)` | `@app.get("/users/{user_id}")` |
| 路径参数 | `c.Param("id")`，手动转换类型 | 函数形参 `user_id: int`，自动转换 |
| 查询参数 | `c.ShouldBindQuery(&q)` | 函数形参 `limit: int = 5` |
| 请求体 | `c.ShouldBindJSON(&req)` | 函数形参 `body: UserIn` |
| 校验规则 | struct 标签 `binding:"required"` | Pydantic 的 `Field(min_length=1)` |
| 校验失败 | 自己写处理函数，默认 400 | 自动 422，结构化错误 |
| 返回 JSON | `c.JSON(http.StatusOK, obj)` | 直接返回对象，`response_model` 过滤 |
| 错误返回 | `c.AbortWithStatusJSON(...)` | `raise HTTPException(...)` |
| 中间件 | `r.Use(func(c *gin.Context) { c.Next() })` | `@app.middleware("http")` |
| 依赖注入 | 构造函数，或 wire / fx | `Depends(函数)` |
| 分组 | `r.Group("/api/v1")` | `APIRouter(prefix="/api/v1")` |
| API 文档 | 需要 swaggo/swag | 自动 |
| 测试 | `httptest` + `ServeHTTP` | `TestClient` |

风格差异：Gin 把所有东西放进 `*gin.Context`，用方法调用取参数；FastAPI 把参数直接写成函数形参。Go 的校验靠字符串标签，错误信息要到运行时才知道；Python 的校验靠类定义，IDE 能直接提示。Go 的错误需要手写处理分支，Python 用异常，框架统一转换成 HTTP 状态码。

## 9. 选型建议

| 场景 | 推荐 | 理由 |
|---|---|---|
| 前后端分离的 API，团队有 .NET 背景 | FastAPI | 心智模型与 Minimal API 几乎一致 |
| 需要高吞吐、低延迟、长连接 | Go（Gin 或标准库） | goroutine 模型和多进程的 Python 不在一个量级 |
| AI 模型、数据处理相关的服务 | FastAPI | 与 PyTorch、NumPy 等生态天然同语言 |
| 内部管理后台、内容网站 | Django | Admin 和内置认证省大量时间 |
| 定时脚本、小工具 | Flask，或不用框架 | 足够简单 |

更常见的做法是混合：Go 负责网关和高并发服务，Python 负责 AI 与数据，二者通过 gRPC 通信。阶段 7 会练习这种互通。

## 10. Python 周边生态

| 需求 | Python 方案 | 对应的 .NET / Go 方案 |
|---|---|---|
| 包与虚拟环境 | uv | NuGet / Go Modules |
| lint 与格式化 | ruff | 分析器 / gofmt |
| 类型检查 | mypy | 编译器 |
| 数据校验与设置 | Pydantic、pydantic-settings | DataAnnotations、配置绑定 |
| ORM 与迁移 | SQLAlchemy、Alembic | EF Core / GORM |
| 任务队列 | Celery、ARQ | Hangfire / asynq |
| 日志 | logging、structlog、loguru | Serilog / slog |
| 测试 | pytest、pytest-asyncio | xUnit / testing |
| 文档 | 自动 OpenAPI | Swashbuckle / swaggo |

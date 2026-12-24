# 阶段 5：Web 框架

> 预计 4 天（Go 约 2.5 天，Python 约 1.5 天）。代码写在 [`go/`](go/) 和 [`py/`](py/)。
> 本阶段结束时完成里程碑 M4，也是**快速通道的终点**。开始前先读 [Python 框架全景](../docs/02-Python框架全景.md) 建立整体认识。

## 学完能做到

- 用 Gin 写出生产级 REST API：路由组、参数绑定与校验、中间件、统一错误处理、测试、优雅关闭。
- 说清 Go 主流 Web 框架的差异和选型依据。
- 用 FastAPI 写出同样的 API，并了解 Flask 和 Django 的定位。
- 把同一个接口用 Gin、FastAPI、ASP.NET Core 三种方式实现并对比。

---

## 第一部分：Go Web 框架

### 5.1 框架全景与选型

| 框架 | 出品方 | 特点 | 与 `net/http` 的关系 | 适用场景 |
|---|---|---|---|---|
| `net/http` | 官方 | 1.22 起支持方法和通配符路由，足以写生产服务 | 本身 | 所有服务的基础 |
| **Gin** | 社区 | 最流行；路由快；中间件链；参数绑定与校验；扩展最多 | 建立在 `net/http` 之上 | 绝大多数 REST API，首选 |
| Echo | 社区 | 与 Gin 定位相同，API 风格略有不同 | 建立在 `net/http` 之上 | 团队已有积累时 |
| Chi | 社区 | 轻量路由器加一组中间件，不引入新的 Context 类型 | 完全兼容，可直接当 `http.Handler` | 想要"标准库加一点便利" |
| Fiber | 社区 | Express 风格，基于 fasthttp | **不兼容** `net/http` | 追求极致吞吐，或从 Node.js 迁移 |
| Hertz | 字节跳动 CloudWeGo | 高性能，分层可扩展，自带代码生成和中间件生态 | 默认用自己的网络库，也提供适配 | 字节系技术栈，配合 Kitex |
| Beego | 社区 | 老牌全功能 MVC 框架 | — | 维护存量项目 |
| go-zero、Kratos | 社区、B 站 | 微服务框架：代码生成、服务治理、配置、日志 | — | 中大型微服务，阶段 7 |

选型结论：

1. **先会标准库**。框架只是在其上加了路由、绑定和中间件的便利。阶段 4 学过的 `Handler`、`httptest`、`http.Server` 在所有框架里都用得上。
2. **学 Gin**。资料、中间件、招人时都最容易。
3. 框架之间的性能差距对绝大多数业务不重要，瓶颈在数据库和下游调用。
4. **Fiber 需要谨慎**：它替换了 `net/http` 的请求响应类型，为标准库写的中间件和库不能直接用。
5. **Hertz / Kitex**：本机已安装 `hz`、`kitex`、`thriftgo`，说明你接触过 CloudWeGo 生态。它主要出现在字节系技术栈里，放到阶段 7 再学。

### 5.2 Gin 核心示例

下面是一个可以直接运行的完整程序，包含了 Gin 最重要的几个部分：

```go
package main

import (
	"errors"
	"log"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// 请求和响应模型。json 标签负责序列化，binding 标签负责校验。
type CreateUserReq struct {
	Name  string `json:"name" binding:"required,min=1,max=20"`
	Email string `json:"email" binding:"required,email"`
}

type UserResp struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var ErrNotFound = errors.New("user not found")

// 中间件的签名是 func(c *gin.Context)。调用 c.Next() 放行，c.Abort 系列方法阻断后续处理。
func requestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("request_id", "req-1") // 在请求范围内传值
		c.Next()
	}
}

// 统一错误处理：处理函数用 c.Error 记录错误并正常返回，由这个中间件统一转成响应。
func errorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}
		err := c.Errors.Last().Err
		if errors.Is(err, ErrNotFound) {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		slog.ErrorContext(c.Request.Context(), "internal error", "err", err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

func getUser(c *gin.Context) {
	c.Error(ErrNotFound) // 真实代码里是 service 层返回的错误
}

func createUser(c *gin.Context) {
	var req CreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil { // 解析并校验请求体
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, UserResp{ID: 1, Name: req.Name, Email: req.Email})
}

// 把路由的组装抽成一个函数，测试时可以直接调用
func newRouter() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New() // 空引擎，中间件自己挑。gin.Default() 等价于 gin.New() 加 Logger 和 Recovery
	r.Use(gin.Recovery(), requestID(), errorHandler())

	api := r.Group("/api/v1")
	{
		api.GET("/users/:id", getUser)
		api.POST("/users", createUser)
	}
	return r
}

func main() {
	// 生产环境用标准库的 http.Server 包一层，才能设置超时和优雅关闭
	srv := &http.Server{Addr: ":8080", Handler: newRouter(), ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
```

测试不需要启动服务器，直接把请求交给引擎：

```go
func TestCreateUser(t *testing.T) {
	r := newRouter()

	body := strings.NewReader(`{"name":"Ada","email":"a@b.c"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
}
```

### 5.3 Gin 知识点详解

**1. 引擎**

- `gin.New()` 创建不带中间件的引擎；`gin.Default()` 自带日志和 panic 恢复。
- `gin.SetMode(gin.ReleaseMode)` 关掉调试信息和控制台警告，生产环境必设。
- `gin.H` 是 `map[string]any` 的别名，用来快速拼 JSON。

**2. 路由组**

- `r.Group("/api/v1", 中间件...)` 创建路由组，中间件只对该组生效。组可以嵌套。
- `r.Group("/api/v1")` 对应 ASP.NET Core 的 `app.MapGroup("/api/v1")`。

**3. 路由参数**

- `:name` 匹配一段，`*path` 匹配剩余全部路径，用 `c.Param("name")` 取值。
- **同一路径位置只能有一种通配写法**，`/users/:id` 与 `/users/:name/new` 会冲突，注册时 panic。

**4. 取参数**

| 方法 | 取什么 |
|---|---|
| `c.Param("id")` | 路径参数 |
| `c.Query("page")`、`c.DefaultQuery("page", "1")` | 查询参数 |
| `c.GetHeader("Authorization")` | 请求头 |
| `c.PostForm("name")`、`c.FormFile("file")` | 表单字段、上传文件 |
| `c.ShouldBindJSON(&req)` | 请求体（JSON） |
| `c.ShouldBindQuery(&q)` | 把查询参数绑到 struct，用 `form` 标签 |
| `c.ShouldBindUri(&u)` | 把路径参数绑到 struct，用 `uri` 标签 |
| `c.ShouldBind(&req)` | 按 `Content-Type` 自动选择 |

取到的值都是字符串，需要自己转换类型，或者用绑定 struct 的方式自动转换。

**5. 校验**

- 规则写在 `binding` 标签里，由 go-playground/validator 执行：`required`、`min`、`max`、`len`、`email`、`url`、`gt`、`gte`、`oneof=a b`、`uuid`。
- 多个规则用逗号分隔，要求全部满足。"或"的关系用 `|`，例如 `binding:"min=3|max=10"` 表示满足其中一个即可。
- 嵌套的切片和 map 用 `dive` 深入一层。
- 自定义规则用 `binding.Validator.RegisterValidation` 注册。
- **默认的错误信息不适合直接给用户看**，实际得到的是类似 `Key: 'CreateUserReq.Name' Error:Field validation for 'Name' failed on the 'required' tag` 的文本。把错误转成 `validator.ValidationErrors` 类型（包 `github.com/go-playground/validator/v10`）再遍历，可以生成友好的提示：

```go
var verrs validator.ValidationErrors
if errors.As(err, &verrs) {
	for _, ve := range verrs {
		msg := ve.Field() + " 不满足 " + ve.Tag()
		_ = msg
	}
}
```

**6. 中间件**

- **签名**：`func(c *gin.Context)`，用 `gin.HandlerFunc` 表示。
- **执行顺序**是洋葱模型：`c.Next()` 之前的代码按注册顺序执行，之后的代码按相反顺序执行。
- **阻断**：`c.Abort()` 阻止后续的处理函数执行；`c.AbortWithStatus(code)`、`c.AbortWithStatusJSON(code, obj)` 是常用组合。
- **作用范围**：`r.Use()` 全局；`group.Use()` 分组；也可以在注册路由时单独挂：`api.GET("/x", mid1, mid2, handler)`。
- **传值**：`c.Set(key, v)` 与 `c.Get(key)`，只在本次请求内有效。
- **记录错误**：`c.Error(err)` 把错误挂到上下文上，不中断执行，之后用 `c.Errors` 读取。注意只有当响应还没写出时，后面的中间件才能统一写错误响应。
- **认证中间件的写法**：

```go
func authRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		user, err := parseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Set("user", user)
		c.Next()
	}
}
```

**7. 统一错误处理**

推荐的做法，与阶段 4 的分层配套：

1. 定义一个应用错误类型，带 HTTP 状态码：

```go
type AppError struct {
	Status  int    // HTTP 状态码
	Code    string // 业务错误码，给前端用
	Message string // 给用户看的信息
	cause   error  // 底层原因，只写日志，不返回
}

func (e *AppError) Error() string { return e.Message }

func NotFound(what string) *AppError {
	return &AppError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: what + " not found"}
}
```

2. `service` 层返回 `*AppError`（或其他错误）。
3. 一个中间件统一转换：是 `*AppError` 就按它的字段返回；其他错误一律 500，并且只返回通用信息，详细原因写日志。

这样处理函数里只剩一行：

```go
if err := h.svc.GetUser(c.Request.Context(), id); err != nil {
	c.Error(err)
	return
}
```

**8. 依赖注入**

- 没有容器。把 handler 写成 struct，依赖通过字段持有，由构造函数传入：

```go
type UserHandler struct {
	svc *service.UserService // 具体类型，或 service 层定义的接口
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}
```

- 在 `main` 里自上而下组装：先创建 repository，再创建 service，再创建 handler，最后注册路由。
- **不要用包级全局变量存依赖**，那样无法替换，也难以测试。

**9. 请求上下文**

`c.Request.Context()` 取得请求的 context，传给 service 层的耗时调用。这就是取消和超时能一路传到数据库的原因。

**10. 优雅关闭**

`gin.Engine` 实现了 `http.Handler`，所以用 `http.Server` 包装后即可使用阶段 3 学过的 `Shutdown`。

**11. 文件、静态资源、模板**

- 上传：`c.FormFile("file")` 与 `c.SaveUploadedFile(f, path)`。要用 `http.MaxBytesReader` 限制大小。
- 静态目录：`r.Static("/static", "./static")`。
- 把静态文件编译进二进制：`//go:embed` 加 `embed.FS`，再用 `r.StaticFS`。
- HTML 模板：`r.LoadHTMLGlob("templates/*")` 与 `c.HTML(200, "index.html", data)`。前后端分离的项目用不到。

**12. 测试**

- 把路由创建抽成 `newRouter(依赖)`，测试里传入假的 service。
- 用 `httptest.NewRequest` 和 `httptest.NewRecorder()` 构造请求和响应记录器，调用 `r.ServeHTTP(w, req)`。
- 断言状态码、响应头、JSON 正文的字段。

**13. API 文档**

- `swaggo/swag`：在注释里写说明，工具扫描后生成 OpenAPI 文件，再用 `gin-swagger` 提供界面。
- `oapi-codegen`：先写 OpenAPI，再生成路由和模型代码，接口先行。
- 两条路线都比 FastAPI 的自动文档费事，这是 Go 没有"运行时类型信息"的代价。

**14. 性能相关的开关**

- 默认使用 `encoding/json`。Gin 支持通过编译标签切换 JSON 库（如 `-tags=sonic`、`-tags=jsoniter`），一般不需要。
- 如果不需要按代理头解析客户端 IP，用 `r.SetTrustedProxies(nil)` 关掉，并消除启动时的警告。

**15. 安全**

- CORS 用 `gin-contrib/cors`，或标准库的 `CrossOriginProtection`。
- 限流用带缓冲 channel 或 `golang.org/x/time/rate` 包装成中间件。
- 请求体大小限制：`http.MaxBytesReader`。
- 认证在阶段 6 展开。

### 5.4 生产级 Gin 项目的结构

```
myapi/
├── cmd/server/main.go          # 组装依赖、注册路由、启动服务
├── internal/
│   ├── handler/                # HTTP 层：只做解析、调用 service、写响应
│   │   ├── user.go
│   │   ├── router.go           # RegisterRoutes(r, deps)
│   │   └── user_test.go        # httptest 测试
│   ├── service/                # 业务逻辑，不认识 gin 和 net/http
│   │   ├── user.go
│   │   └── user_test.go
│   ├── repository/             # 数据访问
│   ├── middleware/             # request id、日志、认证、错误处理
│   ├── dto/                    # 请求和响应模型
│   ├── apperr/                 # AppError
│   └── config/
├── api/openapi.yaml
├── go.mod
└── Dockerfile
```

依赖方向：`handler` → `service` → `repository`。`service` 里定义它需要的接口，`repository` 去实现。

### 5.5 Gin 与 ASP.NET Core 对照

| 概念 | ASP.NET Core（Minimal API） | Gin |
|---|---|---|
| 路由 | `app.MapGet("/users/{id}", ...)` | `api.GET("/users/:id", h.getUser)` |
| 分组 | `app.MapGroup("/api/v1")` | `r.Group("/api/v1")` |
| 路径参数 | 形参自动绑定 | `c.Param("id")` 或 `ShouldBindUri` |
| 查询参数 | `[FromQuery] int page` | `c.Query("page")` 或 `ShouldBindQuery` |
| 请求体 | 形参自动绑定，失败自动返回 400 | `ShouldBindJSON`，**失败要自己处理** |
| 校验 | FluentValidation 等，自动返回 400 | `binding` 标签，失败要自己处理 |
| 中间件 | `app.Use(...)` | `r.Use(...)` |
| 路由级过滤器 | `AddEndpointFilter` | 注册路由时加中间件参数 |
| 统一异常处理 | `UseExceptionHandler` | recover 中间件加 `AppError` 中间件 |
| 请求上下文 | `HttpContext` | `*gin.Context` |
| 依赖注入 | 内置容器 | 构造函数手动注入 |
| 结果 | `TypedResults.Ok(obj)` | `c.JSON(200, obj)` |
| 模型到 JSON 的转换 | 源生成或反射 | `encoding/json` 加标签 |
| 集成测试 | `WebApplicationFactory` | `httptest` 加 `ServeHTTP` |

最大的习惯差异：**ASP.NET Core 会替你处理很多"失败"的情况，Gin 不会**。绑定失败、校验失败、未处理异常都要自己写中间件统一处理。好处是行为完全透明，没有"魔法"。

### 5.6 其他框架要点

**Chi**：喜欢标准库风格的人的首选。处理函数仍然是标准的 `http.HandlerFunc`：

```go
r := chi.NewRouter()
r.Use(middleware.Logger, middleware.Recoverer)
r.Route("/api/v1", func(r chi.Router) {
	r.Get("/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("user " + chi.URLParam(r, "id")))
	})
})
```

**Echo**：与 Gin 类似，有自己的 `echo.Context`，错误处理机制更集中（全局 HTTPErrorHandler）。

**Fiber**：写法接近 Express，`app.Get("/users/:id", func(c *fiber.Ctx) error { return c.JSON(user) })`。记住它的 `fiber.Ctx` 与 `net/http` 不互通。

**Hertz**：CloudWeGo 的 HTTP 框架。通常用 `hz` 工具根据 IDL 生成路由和代码骨架，分层清晰（`biz/handler`、`biz/service`、`biz/dal`），常与 Kitex 的 RPC 服务配合。阶段 7 实践。

---

## 第二部分：Python Web 框架

### 5.7 FastAPI 深入

**推荐的项目结构**：

```
app/
├── main.py            # 创建 app、注册路由和中间件、生命周期
├── deps.py            # 依赖函数：数据库会话、当前用户
├── routers/           # 每个资源一个文件，用 APIRouter
│   └── items.py
├── schemas.py         # Pydantic 模型：请求和响应
├── models.py          # SQLAlchemy 模型（阶段 6）
└── services.py        # 业务逻辑
tests/
```

**`app/main.py`**：

```python
from collections.abc import Iterator
from contextlib import asynccontextmanager

from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse

from .routers import items


@asynccontextmanager
async def lifespan(app: FastAPI) -> Iterator[None]:  # 启动时执行 yield 之前，关闭时执行之后
    # 创建数据库引擎、连接池
    yield
    # 关闭它们


app = FastAPI(lifespan=lifespan)
app.include_router(items.router)


@app.exception_handler(RequestValidationError)  # 自定义校验失败的返回格式
async def validation_handler(request: Request, exc: RequestValidationError) -> JSONResponse:
    return JSONResponse(status_code=422, content={"error": exc.errors()})


@app.middleware("http")
async def add_header(request: Request, call_next):
    response = await call_next(request)
    response.headers["X-App"] = "demo"
    return response
```

**`app/deps.py`**：

```python
from collections.abc import Iterator

from fastapi import Depends, Header, HTTPException, status


def get_service() -> Service:  # 最简单的依赖：一个普通函数
    return Service()


def get_token(authorization: str | None = Header(default=None)) -> str:
    # 读请求头必须显式写 Header()。直接写 str 参数会被当成查询参数。
    if not authorization or not authorization.startswith("Bearer "):
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="No token")
    return authorization.removeprefix("Bearer ")


def get_current_user(token: str = Depends(get_token)) -> dict[str, str]:  # 依赖可以嵌套
    return {"name": "Ada", "token": token}


def get_db() -> Iterator[str]:  # 带 yield 的依赖：响应发出后执行 yield 之后的清理
    with Session(engine) as session:
        yield session
```

**`app/routers/items.py`**：

```python
from fastapi import APIRouter, BackgroundTasks, Depends, HTTPException, Query, status

from ..deps import Service, get_current_user, get_db, get_service

router = APIRouter(prefix="/items", tags=["items"])


def notify(item_id: int) -> None: ...


@router.get("/{item_id}")
def read_item(item_id: int, svc: Service = Depends(get_service), db: Session = Depends(get_db)):
    name = svc.get_name(item_id)
    if name is None:
        raise HTTPException(status_code=404, detail="Item not found")
    return {"name": name}


@router.post("", status_code=status.HTTP_202_ACCEPTED)
def create_item(background: BackgroundTasks, user: dict[str, str] = Depends(get_current_user)):
    background.add_task(notify, 1)  # 响应返回之后在后台执行
    return {"created_by": user["name"]}


@router.get("")
def list_items(limit: int = Query(5, ge=1, le=50)) -> list[int]:
    return list(range(limit))
```

**知识点**：

1. **参数放在哪里，由类型和默认值决定**：
   - 路径里出现的名字是路径参数。
   - `int`、`str`、`bool` 等简单类型是查询参数。
   - Pydantic 模型是请求体。
   - 请求头、Cookie、表单、文件必须显式声明 `Header()`、`Cookie()`、`Form()`、`File()`。
2. **Pydantic 模型同时负责解析、类型转换和校验**，失败自动返回 422，错误信息是结构化的。`response_model` 决定返回哪些字段，多余的会被过滤。
3. **常用参数声明**：`Query(5, ge=1, le=50)`、`Path(gt=0)`、`Field(min_length=1)`；`Annotated[int, Query(ge=1)] = 1` 是另一种写法。
4. **`Depends` 是 FastAPI 的依赖注入**。同一个请求里同一个依赖只执行一次（结果被缓存）；子依赖可以形成链条，认证就是这样实现的；带 `yield` 的依赖相当于 Go 里的 `defer`，或 ASP.NET Core 里实现 `IDisposable` 的服务。
5. **错误**：`raise HTTPException(status_code=404, detail="...")`。自定义异常类配合 `@app.exception_handler` 可以做统一错误格式。
6. **中间件**用装饰器 `@app.middleware("http")`，是全局的，按注册的逆序包裹请求。CORS 用 `app.add_middleware(CORSMiddleware, ...)`。
7. **`async def` 与 `def` 的区别**：`async def` 在事件循环里执行，不能调用阻塞函数；普通 `def` 会自动放到线程池里，可以安全地调用同步的数据库驱动。
8. **`BackgroundTasks`** 适合"响应后顺手做一点事"。重任务或需要重试的任务交给任务队列（阶段 6 的 Celery）。
9. **`lifespan`** 取代了旧的 `on_event("startup")` 写法，用来管理连接池这类全局资源。
10. **自动文档**：`/docs` 是 Swagger 界面，`/redoc` 是 ReDoc，`/openapi.json` 是原始文件。标签和描述来自函数的 docstring。
11. **测试**：`TestClient` 是同步的，进入 `with` 会触发 `lifespan`。异步测试用 `httpx2.AsyncClient` 加 `ASGITransport`。

```python
import pytest
from fastapi.testclient import TestClient

from app.main import app


@pytest.fixture(scope="module")
def client():
    with TestClient(app) as c:
        yield c


def test_list_items(client: TestClient) -> None:
    resp = client.get("/items?limit=3")
    assert resp.status_code == 200
    assert resp.json() == [0, 1, 2]
```

### 5.8 Flask 速览

```python
from flask import Blueprint, Flask, jsonify, request

bp = Blueprint("users", __name__, url_prefix="/api/v1")


@bp.route("/users/<int:user_id>")
def get_user(user_id: int):
    return jsonify({"id": user_id, "name": "Ada"})


@bp.route("/users", methods=["POST"])
def create_user():
    data = request.get_json(silent=True)
    if not data or "name" not in data:  # 校验要自己做
        return jsonify({"error": "name is required"}), 400
    return jsonify(data), 201


def create_app() -> Flask:
    app = Flask(__name__)
    app.register_blueprint(bp)
    return app
```

要点：`Blueprint` 相当于路由组；测试用 `create_app().test_client()`；工厂函数 `create_app` 方便测试和配置切换。

### 5.9 Django 速览

Django 是全功能框架， ORM、迁移、Admin、认证全部内置，项目结构由 `django-admin startproject` 和 `startapp` 生成。命令和模型、视图、DRF 的写法见 [Python 框架全景](../docs/02-Python框架全景.md) 第 6 节。

与 API 框架相比的要点：

- **URL 集中在 `urls.py` 配置**，不是装饰器。
- **模型即数据库表**，`makemigrations` 根据模型的改动自动生成迁移。
- **Admin 后台**：注册模型后自动得到管理界面，适合内部工具。
- **DRF** 提供 `ViewSet` 加 `Router`，几行代码得到整套增删改查；权限、分页、过滤都有现成类。
- **查询的 N+1 问题**：循环里访问外键会触发多次查询，用 `select_related`（SQL 连接）和 `prefetch_related`（两次查询）解决。这与 EF Core 的 `Include` 是同一类问题。
- Django 的异步支持是逐步添加的，使用前查当前版本文档。

### 5.10 Gin 与 FastAPI 并排对照

同一个"创建用户"接口：

```go
// Gin
type CreateUserReq struct {
	Name  string `json:"name" binding:"required,min=1,max=20"`
	Email string `json:"email" binding:"required,email"`
}

func (h *UserHandler) createUser(c *gin.Context) {
	var req CreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := h.svc.Create(c.Request.Context(), req.Name, req.Email)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, user)
}
```

```python
# FastAPI
class CreateUserReq(BaseModel):
    name: str = Field(min_length=1, max_length=20)
    email: EmailStr


@app.post("/users", response_model=UserOut, status_code=201)
def create_user(body: CreateUserReq, svc: UserService = Depends(get_service)):
    return svc.create(body)
```

| 维度 | Gin | FastAPI |
|---|---|---|
| 校验规则的位置 | 字符串标签 | 字段定义，IDE 有提示 |
| 校验失败 | 自己写处理逻辑 | 自动返回 422 |
| 错误传播 | 逐层检查 `err` | 异常加全局处理器 |
| 依赖注入 | 构造函数 | `Depends` |
| 代码量 | 多，但每一步都可见 | 少，框架做了很多 |
| 性能 | 高 | 低，靠多进程弥补 |
| 文档 | 需要额外工具 | 自动 |

---

## 练习

### Go

| 编号 | 任务 | 验收标准 |
|---|---|---|
| ex01 | `go/ex01-gin-todo/`：Gin 版 Todo API，接口与阶段 4 的标准库版一致 | 路由组；请求体用 `ShouldBindJSON` 校验；带 request id、日志、recover、统一错误处理四个中间件 |
| ex02 | `go/ex01-gin-todo/` 的测试 | 每个接口都有 `httptest` 测试，至少覆盖 200、201、400、404 |
| ex03 | `go/ex03-dependency/`：把 ex01 重构成 handler、service、repository 三层 | service 不导入 gin 包；service 的测试用手写的假仓库 |
| ex04 | `go/ex04-middleware/`：实现限流（每秒 10 次）和 CORS 中间件 | 限流用带缓冲 channel 或 `x/time/rate`；写测试证明超限返回 429 |
| ex05 | `go/ex05-chi/`：用 Chi 把 ex01 的路由部分重写 | 对比 Gin：哪些地方更简单，哪些地方要自己写 |
| ex06 | 可选：给 ex01 加上 swaggo 文档 | 能打开 `/swagger/index.html` |

### Python

| 编号 | 任务 | 验收标准 |
|---|---|---|
| py01 | `py/s05_app/`：FastAPI 版 Todo API，接口与 Go 版一致 | 按 `main`、`deps`、`routers`、`schemas` 分文件；带 request id 中间件和统一的异常处理；有 TestClient 测试 |
| py02 | `py/s05_flask_todo.py`：Flask 版，同样接口 | 用 Blueprint 和工厂函数；有测试 |
| py03 | `py/s05_django_todo/`：Django 加 DRF 版，同样接口 | 用 `ModelViewSet` 加 `Router`；用 `makemigrations` 生成迁移；注册到 Admin |
| py04 | 写一篇对照笔记 `py/s05_对比.md` | 三个 Python 框架加 Gin，从校验、依赖注入、测试、文档、代码量五个维度各写一段 |

**里程碑 M4**（限时 3 小时，不看资料）：一个"短链接"服务，Go 和 Python 各一版。

- 接口：创建短链（返回短码）、跳转（302）、查询点击次数。
- 校验 URL 合法性；短码用 `uuid.New()` 的前 8 位，或 Go 1.27 标准库的 `uuid` 包（Python 用 `uuid` 模块）。
- 数据先放内存，带读写锁。
- 两版都有测试，接口行为一致。

---

## 自测

1. Gin 的中间件签名是什么？如何在一个中间件里阻断后续处理？
2. `gin.New()` 和 `gin.Default()` 的区别？
3. `ShouldBindJSON` 校验失败时，Gin 会自动返回 400 吗？
4. `c.Next()` 之前和之后的代码，分别按什么顺序执行？
5. 为什么建议把路由组装抽成 `newRouter` 函数？
6. `*AppError` 这种统一错误类型的做法，好处是什么？
7. 在 Gin 项目里怎样实现依赖注入？为什么不用全局变量？
8. Fiber 与其他框架最大的不同是什么？带来什么风险？
9. FastAPI 中，一个 `str` 类型的形参默认被当作什么？想读请求头应该怎么写？
10. `Depends` 的依赖在一个请求里会被执行几次？
11. `async def` 的路由函数里可以直接调用同步的数据库驱动吗？
12. `lifespan` 的用途是什么？
13. Django 的 `select_related` 解决什么问题？对应 EF Core 的什么？
14. Gin 和 FastAPI 在处理"校验失败"时有什么不同？

<details>
<summary>参考答案</summary>

1. `func(c *gin.Context)`。调用 `c.Abort()`、`c.AbortWithStatus` 或 `c.AbortWithStatusJSON`。
2. `Default` 自带 Logger 和 Recovery 两个中间件，`New` 是空的。
3. 不会。它只返回 error，由调用方决定如何响应。
4. `Next` 之前按注册顺序执行，之后按相反顺序执行。
5. 测试时可以不启动服务器，直接调用 `r.ServeHTTP`，并且可以传入假的依赖。
6. service 层可以返回带 HTTP 语义的错误，而 HTTP 层用一段代码统一转换。底层细节只写日志，不泄露给客户端。
7. 把 handler 写成 struct，依赖放在字段里，由构造函数传入，在 `main` 中组装。全局变量无法替换依赖，也无法并行测试。
8. 它基于 fasthttp，不兼容 `net/http` 的请求响应类型。为标准库写的中间件和库不能直接使用。
9. 查询参数。要写 `authorization: str | None = Header(default=None)`。
10. 一次，同一个请求内结果会被缓存。
11. 不可以，会阻塞事件循环。改用普通 `def` 路由，或使用异步驱动。
12. 管理全局资源的创建和释放，例如连接池，取代了旧的 startup、shutdown 事件。
13. 循环里访问外键导致的多次查询（N+1）。对应 EF Core 的 `Include` 及预先加载。
14. Gin 返回 error，由开发者自己转换成响应；FastAPI 自动返回 422 和结构化的错误信息。

</details>

## 延伸阅读

- [Gin 文档](https://gin-gonic.com/en/docs/)：先看 Examples 里的 Custom Middleware、Model binding and validation、Using middleware。
- [Chi 仓库与文档](https://github.com/go-chi/chi)。
- [CloudWeGo Hertz 文档](https://www.cloudwego.io/zh/docs/hertz/)。
- [FastAPI 文档（中文）](https://fastapi.tiangolo.com/zh/)：Tutorial 全部，Advanced User Guide 里的 Dependencies、Middleware、Background Tasks、Testing。
- [Flask 文档](https://flask.palletsprojects.com/)：Quickstart、Blueprints、Testing。
- [Django 文档](https://docs.djangoproject.com/)：教程（投票应用），以及 [DRF 教程](https://www.django-rest-framework.org/tutorial/quickstart/)。
- 下一阶段：[阶段 6 数据与基础设施](../stage06-data/README.md)。

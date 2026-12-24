# 阶段 6：数据与基础设施

> 预计 4 天（Go 约 3 天，Python 约 1 天）。代码写在 [`go/`](go/) 和 [`py/`](py/)。
> 快速通道到此之后进入"完整通道"：把服务补齐到可以上线的程度。

## 学完能做到

- 用 `database/sql` 写出正确的数据访问层：连接池、事务、NULL、错误映射。
- 在 GORM、ent、sqlc、sqlx 之间做出合理选型，并熟练使用其中一个。
- 用迁移工具管理数据库结构的变化。
- 用 Redis 做缓存和分布式锁，知道缓存的穿透、击穿、雪崩问题及对策。
- 说清消息队列的作用、选型和可靠性保证。
- 用配置、结构化日志、JWT 认证把服务补齐到可上线状态。
- Python 线：熟练使用 SQLAlchemy 2.0、Alembic、redis-py、Celery、pydantic-settings。

---

## 第一部分：Go 知识点

### 6.1 数据库访问的四个层次

| 层次 | 代表库 | 特点 | 对应的 .NET 方案 |
|---|---|---|---|
| 驱动 + `database/sql` | go-sql-driver/mysql、pgx | 手写 SQL，控制力最强 | ADO.NET、`DbCommand` |
| sqlx | jmoiron/sqlx | 在 `database/sql` 上加了 struct 扫描和命名参数 | Dapper |
| sqlc | sqlc-dev/sqlc | 写 SQL，生成类型安全的 Go 代码 | 数据库优先的源生成 |
| ORM | GORM、ent | 模型即代码，关联加载，自动迁移 | EF Core |

选型建议：

- **先掌握 `database/sql`**。上面所有方案都建立在它之上。
- **增删改查为主的业务**：GORM 上手最快，资料最多。
- **SQL 需要精细控制、性能敏感**：sqlc。你写 SQL，工具生成带类型的查询函数，零运行时开销。
- **数据关系复杂、想要编译期类型安全**：ent。它把 schema 写成 Go 代码并生成查询 API。
- **Dapper 用得顺手的人**：sqlx 最接近。

### 6.2 database/sql 深入

**连接池**必须显式配置，默认值不适合生产：

```go
db.SetMaxOpenConns(25)                 // 最多打开的连接数，要小于数据库的上限
db.SetMaxIdleConns(25)                 // 空闲时保留的连接数，建议与最大值接近
db.SetConnMaxLifetime(5 * time.Minute) // 连接的最长寿命，避免用到被中间件掐断的旧连接
db.SetConnMaxIdleTime(2 * time.Minute)
```

**事务**的标准写法，`defer Rollback()` 在提交成功之后是空操作：

```go
// WithTx 在一个事务里执行 fn，fn 返回错误时回滚。
func WithTx(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
```

**数据访问层**的典型函数，注意错误的三种去向：

```go
type UserRepository struct{ db *sql.DB }

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	const q = `SELECT id, name, email FROM users WHERE id = ?`
	var u model.User
	err := r.db.QueryRowContext(ctx, q, id).Scan(&u.ID, &u.Name, &u.Email)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, apperr.NotFound("user") // 没查到：转换成领域错误
	case err != nil:
		return nil, fmt.Errorf("get user %d: %w", id, err) // 其他错误：加上下文后向上传
	}
	return &u, nil
}
```

其他要点：

- **占位符**：MySQL 用 `?`，PostgreSQL 用 `$1`。sqlx 的命名参数是 `:name`。
- **NULL**：扫进 `sql.NullString`、`sql.NullInt64`，或者指针 `*string`。阶段 2 讲过 Go 的 `string` 不能是 nil，这里是它最常见的实际影响。
- **驱动选择**：MySQL 用 `github.com/go-sql-driver/mysql`；PostgreSQL 用 `github.com/jackc/pgx/v5`，它更快，通过 `pgx/v5/stdlib` 兼容 `database/sql`；SQLite 用 `modernc.org/sqlite`。
- **驱动选择**：SQLite 用纯 Go 的 `modernc.org/sqlite`，不需要 C 编译器，交叉编译也简单。`github.com/mattn/go-sqlite3` 依赖 cgo，不推荐。
- **`QueryContext` 的结果集**用完要 `Close`，并在循环结束后检查 `rows.Err()`。
- **必须带 ctx**：用 `QueryRowContext`、`ExecContext` 等，让超时和取消能传到数据库。

| | C# | Go |
|---|---|---|
| 连接 | `DbConnection` | `*sql.DB`（其实是连接池） |
| 参数 | `SqlParameter` | 占位符加参数列表 |
| 映射到对象 | Dapper、EF | 手写 `Scan`，或 sqlx 的 `StructScan` |
| 事务 | `BeginTransaction` | `BeginTx` 加 `defer Rollback` |
| 没查到 | 返回 null | `sql.ErrNoRows` |

### 6.3 ORM：GORM、ent、sqlc

**GORM** 是 Go 最流行的 ORM：

```go
type User struct {
	gorm.Model          // 内置 ID、CreatedAt、UpdatedAt、DeletedAt
	Name  string `gorm:"size:20;not null"`
	Email string `gorm:"uniqueIndex"`
	Posts []Post  // 一对多
}

type Post struct {
	gorm.Model
	Title  string
	UserID uint
}

// 链式调用。一定用占位符传参，不要拼接字符串
db.WithContext(ctx).First(&user, id)
db.WithContext(ctx).Where("name = ?", name).Find(&users)
db.WithContext(ctx).Preload("Posts").Find(&users) // 预加载关联，相当于 EF Core 的 Include

// 闭包事务：返回 error 自动回滚
db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
	return tx.Create(&p).Error
})

db.WithContext(ctx).Model(&user).Update("name", "Ada")
db.WithContext(ctx).Delete(&user) // 有 DeletedAt 字段时是软删除
```

GORM 的要点和坑：

- **约定优先**：表名是复数，主键是 `ID`，自动维护创建和更新时间。
- **零值更新陷阱**：`Updates(User{Name: "X", Email: ""})` 会跳过 `Email`，因为它分不清"零值"和"没传"。只更新部分字段时用 `Select` 指定列，或者用 `map`。
- **`First` 找不到时返回 `gorm.ErrRecordNotFound`**，而 `Find` 找不到不报错。在仓储层把它转换成领域错误。
- **N+1 查询**：循环里访问关联会每次触发一条 SQL，用 `Preload` 解决。
- **`AutoMigrate` 只适合开发和测试**，生产环境用迁移工具（见 6.4）。
- **用依赖注入**，不要把 `*gorm.DB` 放在全局变量里。
- **事务里必须用 `tx`**，不要在闭包里误用外层的 `db`。
- **调试**用 `db.Debug()` 打印 SQL，或把日志级别调到 Info。
- **性能**：批量插入用 `CreateInBatches`，只查需要的列用 `Select`。
- **测试用的数据库**：GORM 配合 SQLite 的纯 Go 驱动时用 `github.com/glebarez/sqlite`。推荐用内存库并限制为单个连接：`sqlite.Open(":memory:")`，再把 `MaxOpenConns` 设为 1。如果用文件型数据库，在 Windows 上要记得关闭连接，否则 `t.TempDir()` 清理时会因为文件被占用而让测试失败。

与 EF Core 的对照：

| | EF Core | GORM | sqlc |
|---|---|---|---|
| 查询方式 | LINQ | 链式调用或原生 SQL | 手写 SQL |
| 类型安全 | 编译期 | 运行期，条件是字符串 | 生成的代码，编译期 |
| 变更跟踪 | 有，`SaveChanges` 时统一提交 | 没有，每条语句立即执行 | 没有 |
| 关联加载 | `Include` | `Preload` | 手写 JOIN |
| 迁移 | 强，自动生成 | `AutoMigrate` 很弱 | 没有，交给迁移工具 |
| 上手难度 | 中 | 低 | 低（会 SQL 的话） |

**ent**（Meta 出品）：把 schema 写成 Go 代码，运行 `ent generate` 生成类型安全的查询 API。关系复杂的模型用很舒服，学习曲线比 GORM 陡。

**sqlc**：在 `.sql` 文件里写查询，在配置里指定表结构，运行 `sqlc generate` 得到带参数和返回类型都正确的 Go 函数。SQL 完全由你掌控，又不需要手写 `Scan`。它不管迁移和关联加载，通常与 golang-migrate 搭配。

### 6.4 数据库迁移

- **为什么不用 `AutoMigrate`**：生产环境需要版本化、可审查、可回滚的迁移，并且与代码发布解耦。
- **golang-migrate**：文件成对出现，`0001_create_users.up.sql` 和 `0001_create_users.down.sql`。可以用命令行执行，也可以用 `embed` 把文件编进程序在启动时执行。执行失败会进入 `dirty` 状态，需要人工处理。
- **goose**：用法类似，支持用 Go 代码写迁移，报错信息更友好。
- **atlas**：声明式迁移，根据期望的 schema 自动计算差异。
- **原则**：
  1. 迁移只向后兼容，先加列后删列，分两次发布。这叫 expand 和 contract。
  2. 迁移在代码发布之前执行。
  3. 不要修改已经执行过的迁移文件。

| | EF Core | Alembic（Python） |
|---|---|---|
| 生成方式 | 根据模型改动生成 | `alembic revision --autogenerate` 根据模型改动生成 |
| 存储 | C# 类或 SQL 文件 | Python 脚本 |

### 6.5 Redis

用 `github.com/redis/go-redis/v9`：

```go
rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

val, err := rdb.Get(ctx, "user:1").Result()
if errors.Is(err, redis.Nil) { // 缓存未命中
	// 查数据库，然后写回缓存
}
rdb.Set(ctx, "user:1", data, 10*time.Minute)
```

- **数据结构与用途**：String 做缓存和计数器，Hash 存对象，List 做简单队列，Set 去重，ZSet 做排行榜，Stream 做消息流。
- **缓存模式**用 cache-aside：读的时候先查缓存，未命中再查数据库并回填；写的时候先更新数据库，再**删除**缓存。
- **三个经典问题**：

| 问题 | 现象 | 对策 |
|---|---|---|
| 穿透 | 查询根本不存在的数据，每次都打到数据库 | 缓存空值并设短过期时间；布隆过滤器 |
| 击穿 | 热点 key 过期的瞬间，大量请求同时查数据库 | 用 `singleflight` 或分布式锁让一个请求去重建 |
| 雪崩 | 大量 key 同时过期，或 Redis 整体不可用 | 过期时间加随机值；多级缓存；限流和降级 |

- **分布式锁**：用 `SET NX PX` 加锁，用 Lua 脚本保证"是自己的锁才释放"：

```go
ok, err := rdb.SetNX(ctx, "lock:order:1", token, 10*time.Second).Result()
if err != nil || !ok {
	return errors.New("lock not acquired")
}
unlock := redis.NewScript(`if redis.call("GET", KEYS[1]) == ARGV[1] then return redis.call("DEL", KEYS[1]) else return 0 end`)
err = unlock.Run(ctx, rdb, []string{"lock:order:1"}, token).Err()
```

- **限流**：固定窗口用 `INCR` 加 `EXPIRE`，滑动窗口用 ZSet，令牌桶用 Lua。
- **Pub/Sub** 轻量，但不保证送达，不可靠的场景才用。需要可靠投递时用消息队列。
- **批量操作**用 `Pipeline`，减少网络往返。

对照：.NET 里是 StackExchange.Redis 和 `IDistributedCache`；Python 里是 redis-py。

### 6.6 消息队列

- **用途**：削峰、解耦、把慢操作异步化。例如"下单后发通知"不应该让用户等发通知完成。
- **选型**：

| 产品 | Go 客户端 | 特点 |
|---|---|---|
| Redis Streams | go-redis | 最轻量，已有 Redis 时顺手可用 |
| RabbitMQ | `github.com/rabbitmq/amqp091-go` | 路由灵活，管理界面完善，适合业务消息 |
| Kafka | `github.com/segmentio/kafka-go`、`github.com/IBM/sarama` | 高吞吐的日志流，适合大数据和事件溯源 |
| NATS | `github.com/nats-io/nats.go` | 轻量、极快；JetStream 提供持久化 |

- **核心概念**：生产者、消费者、主题、分区、位点、确认、重投、死信队列。
- **可靠性**：
  - 消息队列一般保证"至少一次投递"，所以**消费者必须幂等**，重复收到同一条消息不能出问题。
  - "写数据库"和"发消息"需要在一个事务里完成时，用 **outbox 模式**：消息先写进数据库的本地消息表，再由后台可靠地投递出去。
- **消费者的写法**：goroutine 池处理，监听 ctx 取消，处理成功后再确认，失败则重试并指数退避，超过次数进死信队列。

对照：.NET 用 MassTransit 或各产品的官方客户端；Python 用 Celery、kombu。

### 6.7 配置

- **12-Factor 原则**：配置来自环境，代码里不出现环境相关的值。
- **最简单的做法**：环境变量读进 struct，启动时一次性校验。`github.com/kelseyhightower/envconfig` 可以用标签绑定。
- **多来源**：需要同时支持配置文件、环境变量、远程配置时用 viper 或 koanf。koanf 更轻，viper 功能更多。
- **优先级**：默认值 < 配置文件 < 环境变量 < 命令行参数。
- **密钥**：放环境变量或密钥管理服务，绝不写进代码和版本库。
- **不要热重载**，除非确实需要。重启服务更简单可靠。

| | ASP.NET Core | Go | FastAPI |
|---|---|---|---|
| 来源 | appsettings.json、环境变量、命令行 | 环境变量为主，可选配置文件 | `.env` 文件、环境变量 |
| 绑定 | 绑定到 Options 类 | struct 加标签 | Pydantic 模型 |
| 校验 | 启动时验证 | 手写 | 自动 |

### 6.8 日志

- **用 `log/slog`**：JSON 处理器输出结构化日志，便于日志系统采集。
- **级别**：`Debug`、`Info`、`Warn`、`Error`。生产环境通常设为 Info。
- **请求关联**：中间件生成 request id，放进 context；自定义 Handler 从 context 里取出，自动加到每条日志上。这样就能按请求检索全部日志。
- **性能敏感**时用 zap 或 zerolog，它们都提供 slog 的 Handler 适配。
- **规范**：不要用 `fmt.Println` 打日志；错误要记录但不重复记录（阶段 2 的"只处理一次"）；不记录密码、令牌等敏感信息。

### 6.9 认证与安全

**JWT（JSON Web Token）** 是 API 认证的主流方案：服务端签发一个带签名的令牌，之后客户端每次请求带上，服务端只需验证签名，不用查库。用 `github.com/golang-jwt/jwt/v5`：

```go
// 签发： HS256 对称签名，密钥只有服务端知道
func Issue(secret []byte, userID int64) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
}

// 解析：用 WithValidMethods 限定算法，防止"算法混淆"攻击
func Parse(secret []byte, token string) (int64, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(claims.Subject, 10, 64)
}
```

完整流程：

1. **注册**：用 `golang.org/x/crypto/bcrypt` 哈希密码后入库，绝不明文保存。
2. **登录**：校验密码，签发有效期短的 access token，以及有效期长的 refresh token。
3. **中间件**：从 `Authorization: Bearer ...` 取出令牌，解析，把用户放进 `c.Set("user", ...)`。
4. **保护路由**：给路由组挂上这个中间件。

ASP.NET Core 的 `AddAuthentication().AddJwtBearer()` 加 `[Authorize]` 做的就是同样的事，只是配置写在 `Program.cs` 里。

**安全清单**，上线前逐项检查：

| 项目 | 做法 |
|---|---|
| SQL 注入 | 永远用占位符 |
| XSS | 用 `html/template`，不要把用户输入直接拼进 HTML |
| 密码 | bcrypt 或 argon2 哈希 |
| 传输 | 全站 HTTPS |
| CORS | 只允许来源的白名单 |
| 限流 | 防止暴力破解和滥用 |
| 敏感信息 | 不进日志，不进版本库 |
| 依赖漏洞 | `govulncheck ./...` 扫描依赖 |
| 请求体大小 | `http.MaxBytesReader` |

---

## 第二部分：Python 对照

### P6.1 SQLAlchemy 2.0 与 Alembic

```python
from sqlalchemy import Engine, String, create_engine, select
from sqlalchemy.orm import DeclarativeBase, Mapped, Session, mapped_column, relationship, selectinload


class Base(DeclarativeBase):
    pass


class User(Base):
    __tablename__ = "users"
    id: Mapped[int] = mapped_column(primary_key=True)
    name: Mapped[str] = mapped_column(String(20))
    email: Mapped[str | None]  # 可空列：类型里带 None
    posts: Mapped[list["Post"]] = relationship(back_populates="author")


class Post(Base):
    __tablename__ = "posts"
    id: Mapped[int] = mapped_column(primary_key=True)
    author_id: Mapped[int] = mapped_column(foreign_key="users.id")
    author: Mapped[User] = relationship(back_populates="posts")


engine = create_engine("sqlite:///./app.db")

with Session(engine) as session, session.begin():  # begin()：出错自动回滚
    session.add(User(name="Ada"))

with Session(engine) as session:
    user = session.get(User, 1)  # 按主键查
    users = session.scalars(select(User).where(User.name == "Ada")).limit(10)).all()
    # 预加载关联，避免 N+1；相当于 GORM 的 Preload、EF Core 的 Include
    users = session.scalars(select(User).options(selectinload(User.posts))).all()
    user.name = "Ada Lovelace"  # 修改会被跟踪
    session.commit()            # 提交时才生成 UPDATE
```

要点：

- **2.0 风格**：`Mapped[类型]` 加 `mapped_column()`，查询用 `select()` 加 `session.scalars()`。旧教程里的 `Query.get()`、自动提交等写法已过时。
- **Session 是工作单元**：跟踪对象的修改，`commit()` 时统一生成 SQL。这一点像 EF Core 的 `DbContext`，与 GORM 的"每条语句立即执行"不同。
- **关联加载**：默认惰性加载，循环里访问关联会产生 N+1，用 `selectinload` 或 `joinedload`。
- **异步**：`create_async_engine` 加 `AsyncSession`，查询写成 `await session.scalars(...)`，驱动用 asyncpg 或 aiosqlite。
- **测试里的内存数据库**：`sqlite://` 每个连接是独立的库，而测试客户端会在另一个线程里建连接，导致"找不到表"。用 `poolclass=StaticPool` 加 `check_same_thread=False` 共享连接，或者用临时文件。

**Alembic** 管理迁移，相当于 Go 的 golang-migrate：

```bash
uv run alembic init migrations                                   # 初始化
# 在 alembic/env.py 里把 target_metadata 指向你的 Base.metadata
uv run alembic revision --autogenerate -m "create users"         # 根据模型的改动生成脚本
uv run alembic upgrade head                                      # 执行
uv run alembic downgrade -1                                      # 回滚一步
```

### P6.2 redis-py

```python
import redis

r = redis.Redis(host="localhost", decode_responses=True)  # decode_responses：返回 str 而不是 bytes
r.set("user:1", "data", ex=600)
value = r.get("user:1")  # 不存在时返回 None，不像 Go 那样需要判断 redis.Nil
```

异步版本是 `redis.asyncio.Redis`，接口相同，方法前加 `await`。

### P6.3 任务队列：Celery

Go 里用 asynq 或 robfig/cron，Python 里事实标准是 Celery：

```python
from celery import Celery

app = Celery("tasks", broker="redis://localhost:6379/0", backend="redis://localhost:6379/1")


@app.task
def send_email(to: str) -> None: ...


send_email.delay("a@b.c")  # 投递到队列，由 worker 进程执行
```

```bash
uv run celery -A tasks worker --loglevel=info   # 启动 worker
uv run celery -A tasks beat                     # 启动定时调度
```

- **架构**：生产者把任务序列化后放进 broker（Redis 或 RabbitMQ），worker 进程取出执行，结果写入 backend。
- **worker 是独立进程**，可以单独扩容，这与 Go 里"进程内的 goroutine 加 asynq"不同。
- **适用**：发邮件、生成报表、调用慢的外部接口。
- **必须幂等**：任务可能被重复执行。
- 更轻量的替代有 ARQ（基于 asyncio）。

### P6.4 配置：pydantic-settings

```python
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    model_config = SettingsConfigDict(env_file=".env")

    app_name: str = "demo"
    db_url: str  # 没有默认值：缺失时启动就报错
    debug: bool = False


settings = Settings()  # 自动读取环境变量和 .env，并做类型转换与校验
```

它相当于"环境变量绑定到类，启动时校验"，比 Go 里手写的过程省力得多。FastAPI 项目用它配合 `Depends` 注入配置。

### P6.5 日志

标准库 `logging` 够用：`logging.basicConfig(level=logging.INFO)` 后用 `logging.getLogger(__name__)` 取每个模块的 logger。需要结构化 JSON 日志时用 structlog 或 loguru。用 `extra={"request_id": ...}` 传递结构化字段。

### P6.6 FastAPI 的认证

```python
from fastapi import Depends
from fastapi.security import OAuth2PasswordBearer

oauth2_scheme = OAuth2PasswordBearer(
    tokenUrl="auth/login"
)  # 从 Authorization: Bearer 头取令牌，取不到自动 401


def get_current_user(token: str = Depends(oauth2_scheme)) -> User:
    return decode_jwt(token)  # 校验失败时 raise HTTPException(401)


@app.get("/me")
def me(user: User = Depends(get_current_user)):  # 依赖一个需要认证的依赖，路由就受到保护
    return user
```

签发和校验 JWT 用 `pyjwt`（需要 `uv add pyjwt`），密码哈希用 `pwdlib` 或 `argon2-cffi`。

---

## 练习

### Go

| 编号 | 任务 | 验收标准 |
|---|---|---|
| ex01 | `ex01-sql/`：用 `database/sql` 加 `modernc.org/sqlite` 给 Todo 做持久化 | 配置连接池；实现 `WithTx`；处理 NULL；`ErrNoRows` 映射成领域错误；仓储层有测试 |
| ex02 | `ex02-migrations/`：用 golang-migrate 管理 ex01 的表结构 | 写两个版本的迁移（建表、加列），能升级也能回滚 |
| ex03 | `ex03-gorm/`：用 GORM 实现同一个仓储 | 一对多关联并用 `Preload`；处理零值更新陷阱；开启 SQL 日志对比两条路线生成的 SQL |
| ex04 | 可选：`ex04-sqlc/` | 写 3 条 SQL，用 sqlc 生成代码并测试 |
| ex05 | `ex05-redis/`：给用户查询加缓存，并实现一个分布式锁 | cache-aside 模式；用 `singleflight` 防止击穿；过期时间加随机值 |
| ex06 | `ex06-auth/`：注册、登录、受保护的路由 | bcrypt 哈希密码；JWT 限定了算法；中间件把用户放进上下文 |
| ex07 | `ex07-config-log/`：配置 struct 加 JSON 日志加 request id 关联 | 缺少必需配置时启动报错；日志里每条都带 request id |

### Python

| 编号 | 任务 | 验收标准 |
|---|---|---|
| py01 | `py/s06_db/`：SQLAlchemy 模型加 Alembic 迁移，实现 Todo 的仓储 | 用 2.0 风格；`alembic revision --autogenerate` 生成迁移；测试用内存数据库并处理连接共享问题 |
| py02 | `py/s06_redis.py`：redis-py 缓存加分布式锁 | 与 Go 版 ex05 的逻辑一致；写一个不依赖 Redis 服务器的测试（用 `fakeredis`，需要 `uv add fakeredis`） |
| py03 | `py/s06_celery/`：一个 Celery 任务加定时调度 | 能用 `send_email.delay()` 触发；说明 worker 怎么启动 |
| py04 | `py/s06_settings.py` + 认证 | `pydantic-settings` 读取配置；`OAuth2PasswordBearer` 保护路由；JWT 用 pyjwt |
| py05 | 对照笔记 `py/s06_对比.md` | 对比 ORM（EF Core、GORM、SQLAlchemy）、迁移、缓存、任务队列 |

---

## 自测

1. `database/sql` 的连接池需要配置哪四个参数？
2. `WithTx` 里为什么可以无条件写 `defer tx.Rollback()`？
3. `sql.ErrNoRows` 应该怎么处理？
4. GORM 的零值更新陷阱是什么？怎么避免？
5. `db.First` 和 `db.Find` 在"没找到"时的行为有什么不同？
6. 为什么生产环境不应该用 `AutoMigrate`？
7. 缓存的穿透、击穿、雪崩分别指什么？各说一个对策。
8. 释放分布式锁为什么要用 Lua 脚本？
9. 消息队列的"至少一次投递"对消费者意味着什么？什么是 outbox 模式？
10. 解析 JWT 时为什么要用 `WithValidMethods`？
11. SQLAlchemy 的 Session 和 GORM 的 `*gorm.DB` 在"什么时候执行 UPDATE"上有什么不同？
12. Celery 的 worker 是线程还是进程？与 Go 里用 goroutine 做后台任务有什么区别？

<details>
<summary>参考答案</summary>

1. `SetMaxOpenConns`、`SetMaxIdleConns`、`SetConnMaxLifetime`、`SetConnMaxIdleTime`。
2. 事务已经提交或回滚后再调用 `Rollback` 不会报错，是空操作，所以可以无条件写。
3. 它表示"没有这条记录"。在仓储层把它转换成领域里的"未找到"错误，不让上层依赖 `database/sql` 的类型。
4. 用 struct 做 `Updates` 时，零值字段被认为"没有提供"而被跳过。用 `Select` 指定列，或用 `map` 更新。
5. `First` 返回 `gorm.ErrRecordNotFound`，`Find` 不报错，返回空结果。
6. 它只做加法，不能处理删列、改类型等复杂变更，也没有版本记录，无法审查和回滚。
7. 穿透是查询不存在的数据；击穿是热点 key 过期的瞬间大量请求打到数据库；雪崩是大量 key 同时过期。对策依次是：缓存空值或布隆过滤器；`singleflight` 或互斥重建；过期时间加随机值。
8. 需要把"比较持有者"和"删除"作为一步完成，否则锁可能过期后被别人获取，然后把别人的锁删掉。Lua 脚本在 Redis 里原子执行。
9. 消费者必须幂等，同一条消息处理多次的结果要一致。outbox 模式把消息先和业务数据一起写进数据库，再由后台投递，保证两者的原子性。
10. 不限定算法时，攻击者可以把算法改成"不需要签名"的 none，或者利用非对称密钥的混淆绕过签名校验。
11. Session 跟踪对象的修改，到 `commit()` 时才生成 UPDATE；GORM 的每条语句立即执行。
12. 独立的进程，可以单独扩容。Go 通常在同一个进程里用 goroutine 执行后台任务，部署简单，但任务和主进程共存亡。

</details>

## 延伸阅读

- [Go 官方文档 "Accessing relational databases"](https://go.dev/doc/database/)：`database/sql` 的完整教程。
- [GORM 中文文档](https://gorm.io/zh_CN/docs/)：Associations、Transactions、Migrations、Error Handling。
- [sqlc 文档](https://docs.sqlc.dev/)、[ent 文档](https://entgo.io/)。
- [golang-migrate 文档](https://github.com/golang-migrate/migrate)、[goose 文档](https://github.com/pressly/goose)。
- [go-redis 文档](https://redis.io/docs/latest/develop/clients/go/)。
- [golang-jwt 文档](https://pkg.go.dev/github.com/golang-jwt/jwt/v5)。
- [SQLAlchemy 2.0 教程](https://docs.sqlalchemy.org/en/20/tutorial/)、[Alembic 教程](https://alembic.sqlalchemy.org/en/latest/tutorial.html)。
- [Celery 文档](https://docs.celeryq.dev/)：First Steps with Celery、Tasks。
- [FastAPI 文档的安全教程](https://fastapi.tiangolo.com/zh/tutorial/security/)：全程跟着做。
- 下一阶段：[阶段 7 微服务与云原生](../stage07-microservice/README.md)。

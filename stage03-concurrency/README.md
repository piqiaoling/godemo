# 阶段 3：并发

> 预计 3 天，每天约 3 小时。代码写在 [`go/`](go/) 和 [`py/`](py/)。
> 并发是 Go 最大的卖点，也是里程碑 M2 的所在。

## 学完能做到

- 熟练使用 goroutine、channel、`select`、`sync.WaitGroup`、`sync.Mutex`、`sync/atomic`、`context`。
- 实现常见的并发模式，并保证启动的每个 goroutine 都有明确的退出路径。
- 识别并排查数据竞争和 goroutine 泄漏。
- 说清 Python 的 GIL，以及 threading、multiprocessing、asyncio 各自适用的场景。

---

## 第一部分：Go 知识点

### 3.1 并发模型

- **goroutine** 是由 Go 运行时调度的轻量执行单元。初始栈只有几 KB，按需增长，创建和销毁的代价远低于操作系统线程，所以可以同时开几十万个。
- **M:N 调度**：很多 goroutine 复用在少量操作系统线程上。调度器的细节（GMP 模型）放到阶段 9，这里只需要知道效果：**阻塞的 goroutine 不占用线程**。
- `go f()` 启动一个 goroutine，**不返回任何句柄，也没有返回值**。结果和错误要通过 channel 或 context 传回。
- **`main` 返回时，所有 goroutine 直接终止**，不会等待它们。
- 运行时会抢占：一个纯计算的死循环不会永久占住线程。
- 并发单位这么便宜，所以 Go 的服务普遍采用"**一个请求一个 goroutine**"的模型，写法是同步的，不需要异步 API。

三种模型的对照：

| | C# | Go | Python（asyncio） |
|---|---|---|---|
| 并发单元 | `Task`，跑在线程池上 | goroutine | 协程，跑在事件循环上 |
| 需要特殊关键字 | `async`、`await`，沿调用链传染 | 没有 | `async`、`await`，沿调用链传染 |
| 阻塞调用的代价 | 占用线程池线程，多了会耗尽 | 占用一个 goroutine，代价很小 | 阻塞整个事件循环 |
| IO 的写法 | `await client.GetAsync(...)` | `client.Get(url)`，普通写法 | `await client.get(url)` |
| 函数签名是否变化 | `Task<T>` 与 `T` 不同 | 相同 | `Coroutine` 与 `T` 不同 |
| CPU 密集的并行 | 可以 | 可以 | 默认不可以（GIL） |

对 .NET 开发者来说最重要的一点：**Go 里没有 `async` 函数**。你不需要把整条调用链改成异步，也不存在"同步阻塞异步死锁"这类问题。代价是你必须自己考虑 goroutine 的生命周期。

### 3.2 启动与等待

```go
var wg sync.WaitGroup
for i := range 3 {
	wg.Go(func() { // Go 1.25 新增：等价于 Add(1)、启动 goroutine、Done()
		fmt.Println("worker", i) // 1.22 起循环变量每次迭代独立，捕获 i 是安全的
	})
}
wg.Wait() // 等全部结束
```

- 旧写法是三步：`wg.Add(1)`、`go func() { defer wg.Done(); ... }()`、`wg.Wait()`。阅读旧代码时会大量见到。
- **`Add` 必须在启动 goroutine 之前调用**。放到 goroutine 内部会产生竞态：主流程可能在 `Add` 之前就执行了 `Wait`。
- **`WaitGroup` 只能等待，不能收集结果**。需要结果或错误时用 channel 或 errgroup。
- 旧教程里"循环变量在闭包中共享，要在循环体内复制一份"的写法，在 Go 1.22 之后不再需要。

**errgroup**（`golang.org/x/sync/errgroup`）是最常用的第三方并发工具，一次解决"限并发、收集错误、一处出错全部取消"：

```go
import "golang.org/x/sync/errgroup"

g, ctx := errgroup.WithContext(ctx)
g.SetLimit(10) // 最多 10 个并发
for _, url := range urls {
	g.Go(func() error { return fetch(ctx, url) })
}
if err := g.Wait(); err != nil { // 返回第一个发生的错误
	return err
}
```

### 3.3 channel

```go
ch := make(chan int)    // 无缓冲
ch := make(chan int, 10) // 有缓冲，容量 10

ch <- 1      // 发送
v := <-ch    // 接收
v, ok := <-ch // ok 为 false 表示 channel 已关闭且数据已读完
for v := range ch { // 持续接收，直到 channel 被关闭
	fmt.Println(v)
}
close(ch)
```

规则，逐条记住：

- **无缓冲**：发送一直阻塞到有人接收。用于同步交接和信号。
- **有缓冲**：缓冲满了发送才阻塞。用于生产者与消费者之间的缓冲，以及限流。
- **nil channel 的发送和接收都永久阻塞**。select 里可以用它禁用某个分支。
- **由发送方关闭**，可以有多个接收方。接收方不要关闭。
- **不能重复关闭**，也不能关闭 nil channel，都会 panic。
- **向已关闭的 channel 发送会 panic**。所以"谁发送谁关闭"，不要让接收方关闭。
- **关闭后接收**：先读完缓冲里的剩余数据，然后一直返回零值和 `false`。
- **关闭是一种广播**：所有等待的接收方同时解除阻塞。常用于"退出信号"：`close(done)`，各处 `select { case <-done: return }`。
- **方向类型**写在函数签名里表明意图：`func producer(out chan<- int)`、`func consumer(in <-chan int)`。只发送的 channel 不能接收，反之亦然。

| | C# | Go |
|---|---|---|
| 类型 | `Channel<T>` | `chan T` |
| 创建 | `Channel.CreateBounded<T>(n)` | `make(chan T, n)` |
| 写入 | `await ch.Writer.WriteAsync(x)` | `ch <- x` |
| 读取 | `await ch.Reader.ReadAsync()` | `v := <-ch` |
| 完成写入 | `ch.Writer.Complete()` | `close(ch)` |
| 等待多个来源 | 没有内置，需要组合 Task | `select` |

### 3.4 select

`select` 同时等待多个 channel 操作，**第一个就绪的分支被执行**；多个同时就绪时随机选一个。

```go
select {
case v := <-results:
	fmt.Println(v)
case <-ctx.Done(): // 超时或取消
	return ctx.Err()
}
```

- `default` 分支让 select 变成非阻塞：没有任何分支就绪时立即走 default。
- 超时优先用 context，而不是在 `select` 里写 `<-time.After(d)`。
- 旧的写法 `done := make(chan struct{})` 加 `close(done)` 仍然常见于早期代码，现在多数场景可以直接用 `context`。

### 3.5 sync 与 atomic

| 工具 | 用途 | C# 对应 |
|---|---|---|
| `sync.Mutex` | 互斥锁，保护共享数据 | `lock` |
| `sync.RWMutex` | 读写锁，读多写少 | `ReaderWriterLockSlim` |
| `sync.WaitGroup` | 等待一组 goroutine | 没有，通常用 `Task.WhenAll` |
| `sync.Once` | 保证只执行一次 | `Lazy<T>` |
| `sync.Map` | 特定场景的并发 map | `ConcurrentDictionary<K,V>` |
| `sync.Pool` | 临时对象池，减少分配 | `ObjectPool<T>` |
| `sync/atomic` | 无锁的原子操作 | `Interlocked` |

```go
var (
	mu      sync.Mutex // 用零值即可，不需要初始化
	balance int
)

func deposit(n int) {
	mu.Lock()
	defer mu.Unlock()
	balance += n
}

var hits atomic.Int64 // 同样用零值即可

hits.Add(1)
fmt.Println(hits.Load())
```

选择顺序的建议：

1. **优先用 channel** 在 goroutine 之间传递数据的所有权，不共享。
2. 需要共享状态时用 `Mutex` 保护。
3. 简单的计数器和标志位用 `atomic`。
4. `sync.Map` 只在"key 基本不变、读远多于写"时才有优势，一般情况用 `Mutex` 加普通 map。

注意：

- **不要拷贝使用中的锁**。含有 `Mutex` 的结构体要用指针传递，`go vet` 的 copylocks 检查会发现这类问题。
- **map 的并发写是致命错误**，不能恢复。多个 goroutine 访问同一个 map 必须加锁。
- `sync.Pool` 里的对象可能在任何一次垃圾回收时被清空，不要存放需要保证存在的东西。

Go 的一条谚语概括了它的倾向：**不要通过共享内存来通信，而是通过通信来共享内存**。实践中 channel 和 Mutex 都会用，按上面的顺序选即可。

### 3.6 context

`context.Context` 用于**传递取消信号、超时和请求范围的值**，相当于 C# 的 `CancellationToken`。

```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel() // 一定要调用，否则会泄漏

select {
case <-time.After(10 * time.Second):
	fmt.Println("slow")
case <-ctx.Done(): // 2 秒后被关闭
	fmt.Println(ctx.Err()) // context deadline exceeded
}
```

- 四种创建方式：`WithCancel`、`WithTimeout`、`WithDeadline`、`WithValue`。
- **第一个参数是父 context**，取消会沿着树向下传播。
- **惯例：`ctx` 是函数的第一个参数**，命名为 `ctx`。所有可能阻塞的函数都应该接收它。
- **`cancel` 必须被调用**，通常写 `defer cancel()`，否则 context 占用的资源要到超时才释放。
- `ctx.Done()` 返回一个 channel，关闭即表示取消；`ctx.Err()` 说明原因；`ctx.Cause(ctx)` 返回更具体的原因。
- **不要把 context 存进结构体字段**，它应该沿着调用链显式传递。例外是 Web 请求对象，例如 `http.Request` 自带 `Context()`。
- **`WithValue` 只放请求范围的数据**：请求 ID、追踪 ID、当前用户。不要用它传业务参数，key 要用自定义类型，避免冲突。
- 耗时函数里的正确姿势：

```go
func work(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		// 做一小段工作
	}
}
```

| | C# | Go | Python（asyncio） |
|---|---|---|---|
| 取消令牌 | `CancellationToken` | `context.Context` | 任务取消，抛 `CancelledError` |
| 超时 | `new CancellationTokenSource(超时)` | `context.WithTimeout` | `asyncio.timeout(...)` |
| 传递方式 | 显式参数 | 显式参数，惯例在第一位 | 通常隐式，随任务传递 |
| 携带数据 | 不支持，用其他方式 | `WithValue` | 不支持 |

### 3.7 常见并发模式

**生产者与消费者**：

```go
jobs := make(chan int, 100)
results := make(chan int, 100)

go func() { // 生产者
	for i := range 10 {
		jobs <- i
	}
	close(jobs)
}()

for job := range jobs { // 消费者，jobs 关闭后循环结束
	results <- job * 2
}
close(results)
```

**固定数量的 worker 处理一批任务**：

```go
func worker(ctx context.Context, jobs <-chan int, results chan<- string) {
	for job := range jobs {
		select {
		case results <- fmt.Sprintf("done %d", job):
		case <-ctx.Done():
			return
		}
	}
}
```

**分散聚合（fan-out、fan-in）**：把任务分发给多个 worker，再把结果汇总到一个 channel。

**管道**：多个阶段串联，每个阶段读一个 channel、写一个 channel。

**只取第一个结果**：

```go
func first(ctx context.Context, sources ...func(context.Context) (string, error)) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // 拿到结果后取消其他 goroutine

	results := make(chan string, len(sources)) // 缓冲长度等于生产者数量，避免其他 goroutine 发送时阻塞
	for _, source := range sources {
		go func() {
			if v, err := source(ctx); err == nil {
				results <- v
			}
		}()
	}
	select {
	case v := <-results:
		return v, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
```

要点：`defer cancel()` 让其余 goroutine 尽快退出，`results` 的缓冲保证它们即使晚到也不会阻塞在发送上。

**非阻塞发送**：

```go
select {
case ch <- v:
default: // 缓冲已满，丢弃或走降级逻辑
}
```

**限速**：`golang.org/x/time/rate` 的 `rate.Limiter`，或者用一个带缓冲的 channel 当信号量：

```go
sem := make(chan struct{}, 5) // 最多 5 个并发
for _, task := range tasks {
	sem <- struct{}{} // 获取
	go func() {
		defer func() { <-sem }() // 释放
		run(task)
	}()
}
```

**退出信号**：`close(done)` 一次通知所有 goroutine。现在更常见的是用 context。

**定时与周期任务**：`time.After(d)` 返回一个 channel；`time.Ticker` 周期性触发。不再使用时要调用 `ticker.Stop()`。

### 3.8 数据竞争

**数据竞争**指两个以上的 goroutine 同时访问同一块内存，并且至少有一个在写。结果不可预测，而且通常在测试环境里无法复现。

**检测工具**是竞态检测器：`go test -race`、`go run -race`。它会报告发生竞争的变量和 goroutine 调用栈。

它长这样。下面这个程序有两个 goroutine 不加锁地修改同一个变量：

```go
var (
	n  int
	wg sync.WaitGroup
)
for range 2 {
	wg.Go(func() {
		for range 1000 {
			n++ // 没有加锁
		}
	})
}
wg.Wait()
```

用 `go run -race` 运行，报告指出冲突发生在 `main.go` 的第 18 行，并给出两个 goroutine 各自的创建位置：

```text
==================
WARNING: DATA RACE
Read at 0x… by goroutine 9:
  main.main.func1()
      racy/main.go:18 +0x…

Previous write at 0x… by goroutine 8:
  main.main.func1()
      racy/main.go:18 +0x…

Goroutine 9 (running) created at:
  sync.(*WaitGroup).Go()
      sync/waitgroup.go:238 +0x…
==================
racy count: 2000
Found 1 data race(s)
exit status 66
```

注意两点。第一，这个程序最后打印的计数**恰好是正确的 2000**，仍然被判定有竞争，所以"结果对"不能证明并发代码没问题。第二，带 `-race` 运行的程序在发现竞争后以状态码 66 退出，CI 可以据此判定失败。

**前置条件**：竞态检测器依赖 cgo 和 gcc。Windows 上需要先安装现代的 C 编译器，例如 MSYS2 的 `mingw-w64-ucrt-x86_64-gcc`，并确认它在 PATH 上。本机已经配置好，可以直接使用（见根目录 [README](../README.md)）。如果 `go test -race` 报 `-race requires cgo` 或 `gcc: execution failed`，说明没找到编译器，或者编译器太旧。

**用法要点**：

- `-race` 只报告**运行时真的发生过**的竞争，所以测试必须真正跑到并发的路径才算数。
- 它会让程序慢几倍、内存占用增加数倍，所以只在测试和调试时开启，不用于生产构建。
- 涉及并发的测试一律加 `-race` 运行，并放进 CI。

常见的竞争场景：

- 多个 goroutine 写同一个 map。
- 闭包修改外层的共享变量而不加锁。
- 先检查再使用：`if !exists { m[k] = v }`，检查和使用之间被其他 goroutine 插入。

**Go 内存模型**定义了哪些操作之间有"先后发生"的保证，了解几条最基本的就够日常使用：

- channel 的**发送**先于对应的**接收**完成。
- `Mutex` 的 `Unlock` 先于后续对同一把锁的 `Lock` 返回。
- `go` 语句本身先于新 goroutine 开始执行。
- `sync.Once`、`sync.WaitGroup` 的 `Wait` 返回、`atomic` 操作也有相应的保证。

实际建议只有一条：**跨 goroutine 共享的数据，要么用 channel 传递，要么加锁，要么用 atomic**。不要依赖"看起来不会同时发生"。

### 3.9 goroutine 泄漏

goroutine 阻塞在 channel 的发送或接收上，而对方永远不会到来，它就泄漏了，持有的内存也一起泄漏。

- **检测**：`runtime.NumGoroutine()` 前后对比；`pprof` 的 goroutine profile；Go 1.27 新增的 `goroutineleak` profile；第三方的 `go.uber.org/goleak` 可以在测试结束时断言没有泄漏。
- **预防**：每写一个 `go`，问一句"它什么时候退出"。凡是带 `for` 循环的 goroutine，都要有退出条件，通常就是 `ctx.Done()` 或一个关闭的 channel。

### 3.10 优雅退出

```go
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{Addr: ":8080", Handler: mux}
	go srv.ListenAndServe()

	<-ctx.Done()          // 等待 Ctrl+C 或 SIGTERM
	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(shutCtx) // 停止接收新请求，等正在处理的请求完成
}
```

后台任务同理：监听 `ctx.Done()`，退出前用 `WaitGroup` 等它们收尾。

---

## 第二部分：Python 对照

### P3.1 GIL

**GIL（全局解释器锁）**保证同一时刻只有一个线程在执行 Python 字节码。后果：

- **多线程不能加速 CPU 密集的计算**，甚至因为切换开销更慢。
- **线程在做 IO 等待时会释放 GIL**，所以多线程对 IO 密集任务有效。
- 用 C、Rust 写的扩展（NumPy 等）在重计算时会释放 GIL，所以它们可以多线程并行。
- Python 3.13 提供了实验性的无 GIL 构建，3.14 转为正式支持。本机是 3.12，没有这个能力。

对照：Go 的 goroutine 默认可以并行使用多个核心，运行时调度器负责把 goroutine 分发到线程上；C# 的线程也是真正的并行。

### P3.2 threading 与 multiprocessing

```python
from concurrent.futures import ProcessPoolExecutor, ThreadPoolExecutor

with ThreadPoolExecutor(max_workers=10) as pool:  # IO 密集
    results = list(pool.map(fetch, urls))

with ProcessPoolExecutor(max_workers=4) as pool:  # CPU 密集，每个进程有自己的解释器和 GIL
    results = list(pool.map(heavy_compute, chunks))
```

- `threading` 模块：共享内存，受 GIL 限制。适合 IO 密集。同步工具：`threading.Lock`、`queue.Queue`（线程安全的队列，相当于 Go 的 channel）。
- `multiprocessing`：独立进程，真正的并行，但进程的创建开销大，数据要序列化后传递。
- 选型口诀：**IO 密集用线程或 asyncio，CPU 密集用进程，或者换 Go**。

### P3.3 asyncio

```python
import asyncio
import httpx2


async def fetch(client: httpx2.AsyncClient, url: str) -> int:
    resp = await client.get(url, timeout=5.0)
    return resp.status_code


async def main() -> None:
    async with asyncio.TaskGroup() as tg:  # 3.11 起：一处出错，其余任务全部取消
        tasks = [tg.create_task(fetch(client, url)) for url in urls]
    print([t.result() for t in tasks])
    async with asyncio.timeout(2.0):  # 超时
        await slow_call()
```

- `async def` 定义协程，调用它得到协程对象，必须被等待或调度才执行。
- **只有在 `await` 处才会切换**。协程里调用阻塞函数（`time.sleep`、同步的数据库驱动）会卡住整个事件循环。阻塞调用要放进 `asyncio.to_thread(...)`。
- `asyncio.gather` 等待多个协程；`asyncio.TaskGroup` 是带取消传播的版本，相当于 errgroup；`asyncio.Queue`、`asyncio.Lock`、`asyncio.Semaphore` 对应 channel、Mutex、限流信号量。
- 必须使用异步库：HTTP 用 httpx2，数据库用 `sqlalchemy.ext.asyncio` 配 asyncpg 或 aiosqlite。
- 心智模型与 C# 的 async/await 高度一致。

| 操作 | Go | C# | Python（asyncio） |
|---|---|---|---|
| 启动并发 | `go f()` | `Task.Run(() => ...)`，或直接调用异步方法 | `tg.create_task(coro())` |
| 等待全部 | `wg.Wait()`，`g.Wait()` | `await Task.WhenAll(tasks)` | `await asyncio.gather(...)` |
| 带取消的等待全部 | errgroup | `CancellationToken` 配合 `WhenAll` | `async with asyncio.TaskGroup()` |
| 超时 | `context.WithTimeout` | `CancellationTokenSource(超时)` | `async with asyncio.timeout(...)` |
| 取消 | `ctx.Done()` | `ct.IsCancellationRequested` | 抛出 `asyncio.CancelledError` |
| 互斥 | `sync.Mutex` | `lock` | `asyncio.Lock` |
| 队列 | channel | `Channel<T>` | `asyncio.Queue` |
| 限流 | 带缓冲 channel、semaphore | `SemaphoreSlim` | `asyncio.Semaphore` |

---

## 练习

### Go

| 编号 | 任务 | 验收标准 |
|---|---|---|
| ex01 | `ex01-ping/main.go`：并发请求 10 个 URL（用 `http.Client` 设 2 秒超时），打印各自状态和总耗时 | 总耗时接近最慢的那一个，而不是全部相加；用 errgroup 或 `WaitGroup.Go` |
| ex02 | `ex02-workerpool/`：固定 3 个 worker 处理 20 个任务 | 用两个 channel；主流程在所有任务处理完后退出，没有 goroutine 阻塞在发送上 |
| ex03 | `ex03-pipeline/`：三阶段管道：生成数字、求平方、求和 | 每个阶段的 goroutine 都能退出；最终结果正确 |
| ex04 | `ex04-first/`：三个"数据源"并发查询，取第一个成功的结果，整体 1 秒超时 | 返回后其余 goroutine 都退出（用 `runtime.NumGoroutine()` 前后对比验证） |
| ex05 | `ex05-ratelimit/`：限制每秒最多处理 5 个任务 | 用带缓冲 channel 实现，再对比 `golang.org/x/time/rate` |
| ex06 | `ex06-counter/`：并发计数器，分别用 `Mutex` 和 `atomic.Int64` 实现 | 1000 个 goroutine 各加 100 次，结果等于 100000；写测试 |
| ex07 | `ex07-leak/`：先写一个必然泄漏的函数，再修复 | 注释里说明泄漏原因和修复方法 |

**里程碑 M2**（限时 60 分钟，不看资料）：并发抓取器。

- 输入：一个 URL 列表。输出：每个 URL 的状态码和耗时。
- 最多 10 个并发，整体 2 秒超时，按 Ctrl+C 能干净退出。
- 单个 URL 失败不影响其他 URL，错误要汇总报告。
- 完成后没有 goroutine 泄漏。
- 至少有一个测试，用 `httptest` 起本地服务代替外网。

### Python

| 编号 | 任务 | 验收标准 |
|---|---|---|
| py01 | `py/s03_threads.py`：用 `threading` 和 `queue.Queue` 实现生产者消费者 | 主线程在所有任务处理完后退出；对照 Go 的 worker pool 写法 |
| py02 | `py/s03_gil.py`：同一个 CPU 密集函数，分别用单线程、`ThreadPoolExecutor`、`ProcessPoolExecutor` 运行并计时 | 记录三组耗时，验证"多线程不加速，多进程加速"；注释写明原因 |
| py03 | `py/s03_async.py`：用 asyncio 并发请求若干 URL（用 `httpx2`），带整体超时 | 用 `asyncio.TaskGroup` 或 `gather`；在协程里故意调用 `time.sleep` 观察事件循环被阻塞的现象，再改用 `asyncio.sleep` 对比 |
| py04 | `py/test_s03_async.py`：给 py03 写异步测试 | 使用 `@pytest.mark.asyncio` 和 `httpx2.ASGITransport`，不访问外网 |

额外练习：`E:\Go\go-learning-demo` 的 ch07。

---

## 自测

1. goroutine 和操作系统线程的关系是什么？阻塞的 goroutine 会占用线程吗？
2. `WaitGroup.Add(1)` 写在 goroutine 内部为什么是错的？
3. 无缓冲 channel 和缓冲为 1 的 channel 有什么区别？各举一个用途。
4. 向已关闭的 channel 发送、接收、再次关闭，分别会发生什么？
5. channel 应该由发送方还是接收方关闭？为什么？
6. nil channel 的发送和接收会发生什么？有什么用处？
7. `select` 在多个分支同时就绪时如何选择？
8. `context` 的 `cancel` 不调用会怎样？
9. 为什么不建议把 context 存到结构体字段里？
10. 并发写 map 会发生什么？能恢复吗？
11. 什么是 goroutine 泄漏？怎么发现？
12. 竞态检测器依赖什么？"被 `-race` 报告有竞争"和"测试结果不对"之间是什么关系？
13. GIL 对 Python 多线程意味着什么？IO 密集和 CPU 密集各应该选什么方案？
14. asyncio 协程里调用 `time.sleep(1)` 会发生什么？

<details>
<summary>参考答案</summary>

1. 多对多：大量 goroutine 被调度到少量线程上。阻塞的 goroutine 不占用线程，运行时会把线程让给别的 goroutine。
2. `Wait` 可能在 `Add` 之前执行，导致主流程不等待就继续。
3. 无缓冲的发送要等到有人接收；缓冲为 1 的发送在缓冲为空时立即成功。前者用于同步交接和信号，后者用于一次性通知或限流。
4. 发送会 panic；接收先读完剩余数据，然后返回零值和 `false`；再次关闭会 panic。
5. 发送方。接收方无法知道是否还有其他发送方，提前关闭可能导致发送方 panic。
6. 永久阻塞。在 select 里可以用 nil channel 禁用某个分支。
7. 随机选一个。
8. context 关联的资源要等到超时或父 context 取消才释放，造成延迟释放。所以要 `defer cancel()`。
9. context 的生命周期是一次调用，应该显式地沿调用链传递，存进结构体会让生命周期变得模糊。请求对象是例外。
10. 触发致命错误，程序直接终止，`recover` 无效。
11. goroutine 永久阻塞而无法退出。用 goroutine profile、`runtime.NumGoroutine()` 对比、Go 1.27 的 `goroutineleak` profile 或 goleak 发现。
12. 依赖 cgo 和 gcc，Windows 上需要先装好 C 编译器。有数据竞争的程序，结果也可能恰好正确；检测器报告的是"运行时发生过没有同步的并发读写"，所以要靠它而不是靠结果来判断并发代码是否正确。
13. 多线程不能并行执行字节码。IO 密集用线程或 asyncio；CPU 密集用多进程，或者交给 Go 服务。
14. 整个事件循环被阻塞 1 秒，其他协程都无法推进。应该用 `await asyncio.sleep(1)`。

</details>

## 延伸阅读

- [Effective Go](https://go.dev/doc/effective_go)：Concurrency、Channels、Channels of channels、Parallelization、A leaky buffer、Errors、Recover。
- [Go 官方博客的 "Go Concurrency Patterns"](https://go.dev/blog/pipelines)：管道、扇出扇入、取消。
- [Go 官方博客的 "Context and struct types"](https://go.dev/blog/context-and-structs)：为什么不把 context 放进结构体。
- [Go 官方博客的 "Introducing the Go Race Detector"](https://go.dev/blog/race-detector)。
- [Go 内存模型](https://go.dev/ref/mem)：有余力时读。
- [100 Go Mistakes](https://github.com/teivah/100-go-mistakes)：并发部分。
- [Python 官方文档：threading](https://docs.python.org/zh-cn/3.12/library/threading.html)、[multiprocessing](https://docs.python.org/zh-cn/3.12/library/multiprocessing.html)、[asyncio](https://docs.python.org/zh-cn/3.12/library/asyncio.html)。
- 下一阶段：[阶段 4 标准库与工程化](../stage04-stdlib/README.md)。

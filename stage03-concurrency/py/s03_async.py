"""asyncio 并发请求：整体超时，并对比阻塞 time.sleep 与 asyncio.sleep。"""

import asyncio
import time

import httpx2


async def fetch(client: httpx2.AsyncClient, path: str) -> int:
    resp = await client.get(path)
    return resp.status_code


async def fetch_all(urls: list[str], timeout: float = 2.0) -> list[int]:
    async with httpx2.AsyncClient(timeout=timeout) as client:
        async with asyncio.timeout(timeout):
            return list(await asyncio.gather(*(fetch(client, u) for u in urls)))


async def blocking_sleeps() -> float:
    """在协程里调用 time.sleep 会阻塞整个事件循环，总耗时接近串行累加。"""
    start = time.perf_counter()

    async def one() -> None:
        time.sleep(0.05)

    await asyncio.gather(*(one() for _ in range(4)))
    return time.perf_counter() - start


async def nonblocking_sleeps() -> float:
    """改用 asyncio.sleep 后，等待时间重叠，总耗时接近单次睡眠。"""
    start = time.perf_counter()
    await asyncio.gather(*(asyncio.sleep(0.05) for _ in range(4)))
    return time.perf_counter() - start


async def app(scope, receive, send):  # noqa: ANN001, ANN202
    """最小 ASGI 应用，供测试用，不访问外网。"""
    if scope["type"] != "http":
        return
    await asyncio.sleep(0.01)
    body = b'{"ok":true}'
    await send(
        {
            "type": "http.response.start",
            "status": 200,
            "headers": [(b"content-type", b"application/json")],
        }
    )
    await send({"type": "http.response.body", "body": body})


if __name__ == "__main__":
    print("阻塞版耗时:", round(asyncio.run(blocking_sleeps()), 3))
    print("非阻塞版耗时:", round(asyncio.run(nonblocking_sleeps()), 3))

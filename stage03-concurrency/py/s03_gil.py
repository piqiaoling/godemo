"""验证 GIL：CPU 密集任务用多线程不加速，用多进程才能利用多核。"""

import concurrent.futures
import time


def cpu_bound(n: int) -> int:
    total = 0
    for i in range(n):
        total += i * i
    return total


def measure(n: int = 1_000_000, tasks: int = 4) -> dict[str, float]:
    timings: dict[str, float] = {}

    start = time.perf_counter()
    for _ in range(tasks):
        cpu_bound(n)
    timings["single"] = time.perf_counter() - start

    # GIL 使同一时刻只有一个线程执行 Python 字节码，多线程无法加速 CPU 密集计算。
    start = time.perf_counter()
    with concurrent.futures.ThreadPoolExecutor(max_workers=tasks) as pool:
        list(pool.map(cpu_bound, [n] * tasks))
    timings["thread"] = time.perf_counter() - start

    # 每个进程有独立的解释器和 GIL，因此可以并行利用多个 CPU 核心。
    start = time.perf_counter()
    with concurrent.futures.ProcessPoolExecutor(max_workers=tasks) as pool:
        list(pool.map(cpu_bound, [n] * tasks))
    timings["process"] = time.perf_counter() - start
    return timings


if __name__ == "__main__":
    for kind, elapsed in measure().items():
        print(f"{kind}: {elapsed:.3f}s")

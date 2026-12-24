"""用 cProfile 与 NumPy 向量化对比一个慢脚本。

运行: uv run python -m cProfile -s cumtime stage09-advanced/py/s09_profile/profile_demo.py
"""

import cProfile
import io
import pstats
import time

import numpy as np


def slow_dot(a: list[float], b: list[float]) -> float:
    return sum(x * y for x, y in zip(a, b, strict=True))


def numpy_dot(a: list[float], b: list[float]) -> float:
    return float(np.dot(np.asarray(a, dtype=np.float64), np.asarray(b, dtype=np.float64)))


def measure(n: int = 200_000) -> dict[str, float]:
    a = [float(i % 10) for i in range(n)]
    b = [float(i % 7) for i in range(n)]
    arr_a, arr_b = np.asarray(a), np.asarray(b)
    timings: dict[str, float] = {}
    for name, fn in (
        ("python_loop", lambda: slow_dot(a, b)),
        ("numpy", lambda: float(np.dot(arr_a, arr_b))),
    ):
        start = time.perf_counter()
        fn()
        timings[name] = time.perf_counter() - start
    return timings


def profile_slow_dot(n: int = 50_000) -> str:
    a = [float(i % 10) for i in range(n)]
    b = [float(i % 7) for i in range(n)]
    prof = cProfile.Profile()
    prof.enable()
    slow_dot(a, b)
    prof.disable()
    buf = io.StringIO()
    pstats.Stats(prof, stream=buf).sort_stats("cumtime").print_stats(5)
    return buf.getvalue()


if __name__ == "__main__":
    for name, elapsed in measure().items():
        print(f"{name}: {elapsed:.4f}s")
    print(profile_slow_dot())

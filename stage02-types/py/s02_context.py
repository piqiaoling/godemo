"""上下文管理器：计时器与临时切换目录，异常路径下也能正确清理。"""

import contextlib
import os
import time
from collections.abc import Iterator


@contextlib.contextmanager
def timer() -> Iterator[list[float]]:
    result: list[float] = [0.0]
    start = time.perf_counter()
    try:
        yield result
    finally:
        result[0] = time.perf_counter() - start


@contextlib.contextmanager
def chdir(path: str | os.PathLike[str]) -> Iterator[None]:
    prev = os.getcwd()
    os.chdir(path)
    try:
        yield
    finally:
        os.chdir(prev)


if __name__ == "__main__":
    with timer() as elapsed:
        sum(range(1000))
    print(f"耗时 {elapsed[0]:.6f}s")

"""生成器逐行读取大文本，装饰器统计调用次数并保留原函数元信息。"""

import functools
from collections.abc import Callable, Iterator
from pathlib import Path
from typing import Any


def count_calls[T](func: Callable[..., T]) -> Callable[..., T]:
    @functools.wraps(func)
    def wrapper(*args: Any, **kwargs: Any) -> T:
        wrapper.calls += 1  # type: ignore[attr-defined]
        return func(*args, **kwargs)

    wrapper.calls = 0  # type: ignore[attr-defined]
    return wrapper


def iter_lines(path: str | Path) -> Iterator[str]:
    """逐行产生文本，不会把整个文件读入内存。"""
    with Path(path).open(encoding="utf-8") as fh:
        for line in fh:
            yield line.rstrip("\r\n")


@count_calls
def add(a: int, b: int) -> int:
    return a + b


if __name__ == "__main__":
    print(add(1, 2), add.calls, add.__name__)

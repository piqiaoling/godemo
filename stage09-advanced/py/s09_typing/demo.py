"""Python 3.12 类型系统演示：Protocol、TypedDict、PEP 695 泛型参数、overload。"""

from collections.abc import Callable
from typing import Protocol, TypedDict, overload


class Greeter(Protocol):
    """结构化类型：隐式接口，与 Go 的接口思路一致。"""

    def greet(self, name: str) -> str: ...


class EnglishGreeter:
    def greet(self, name: str) -> str:
        return f"Hello, {name}"


class UserDict(TypedDict):
    id: int
    name: str


def decorate_with_log[**P](fn: Callable[P, str]) -> Callable[P, str]:
    """PEP 695 的 ParamSpec 类型参数让装饰器保留被装饰函数的参数签名。"""

    def wrapper(*args: P.args, **kwargs: P.kwargs) -> str:
        return "[log] " + fn(*args, **kwargs)

    return wrapper


@overload
def double(value: int) -> int: ...


@overload
def double(value: str) -> str: ...


def double(value: int | str) -> int | str:
    return value * 2

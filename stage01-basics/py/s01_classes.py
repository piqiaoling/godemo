"""类、dataclass、Protocol —— 对照 C# 的 class / record / interface 和 Go 的 struct / 接口。

运行：uv run python stage01-basics/py/s01_classes.py
"""

from dataclasses import dataclass
from typing import Protocol


# 1) 普通类：__init__ ≈ 构造函数；self ≈ this（必须显式写成第一个参数）。
class User:
    def __init__(self, user_id: int, name: str) -> None:
        # 属性直接在实例上创建，不需要事先声明字段
        self.user_id = user_id
        self.name = name

    # @property ≈ C# 的只读属性 getter
    @property
    def display_name(self) -> str:
        return f"{self.user_id}:{self.name}"

    # 双下划线方法（dunder）≈ 重写 ToString / 运算符重载：__eq__、__repr__、__len__、__lt__ ...
    def __repr__(self) -> str:  # ≈ override string ToString()
        return f"User({self.user_id}, {self.name})"


# 2) dataclass ≈ C# 的 record：自动生成 __init__、__repr__、__eq__
@dataclass(frozen=True)  # frozen=True ≈ 不可变 record
class Point:
    x: float
    y: float

    def distance_to(self, other: "Point") -> float:
        return ((self.x - other.x) ** 2 + (self.y - other.y) ** 2) ** 0.5


# 3) 结构化类型：Protocol ≈ Go 的接口（隐式实现、鸭子类型）。
#    对照：ABC / 抽象基类像 C# 的 interface —— 必须显式继承才算实现。
class Shape(Protocol):
    def area(self) -> float: ...


@dataclass
class Rect:
    w: float
    h: float

    def area(self) -> float:
        return self.w * self.h


def total_area(shapes: list[Shape]) -> float:  # list[Shape] ≈ List<IShape>
    return sum(s.area() for s in shapes)  # 生成器表达式 ≈ shapes.Sum(s => s.Area())


def main() -> None:
    u = User(1, "Ada")
    print(u.display_name, u)

    p, q = Point(0, 0), Point(3, 4)
    print(p == Point(0, 0), p.distance_to(q))  # 按值比较（record 风格）

    # Rect 没有任何地方写"它实现了 Shape"，结构对得上就行 —— 和 Go 的接口一样
    print(total_area([Rect(3, 4), Rect(2, 5)]))


if __name__ == "__main__":
    main()

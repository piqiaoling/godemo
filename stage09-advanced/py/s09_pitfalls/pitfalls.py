"""Python 常见坑：每个都给出错误示范与修复版。"""


def append_bad(item: int, bucket: list[int] = []) -> list[int]:  # noqa: B006
    """坑：可变默认参数在定义时只创建一次，多次调用共享同一个列表。"""
    bucket.append(item)
    return bucket


def append_good(item: int, bucket: list[int] | None = None) -> list[int]:
    """修复：默认 None，在函数内创建新列表。"""
    if bucket is None:
        bucket = []
    bucket.append(item)
    return bucket


def late_binding_bad() -> list[object]:
    """坑：闭包捕获的是变量本身，循环结束后 i 已是最终值。"""
    funcs = []
    for i in range(3):
        funcs.append(lambda: i)  # noqa: B023
    return [f() for f in funcs]


def late_binding_good() -> list[object]:
    """修复：用默认参数或 functools.partial 绑定当前值。"""
    funcs = [lambda i=i: i for i in range(3)]
    return [f() for f in funcs]


def is_vs_eq_bad() -> bool:
    """坑：is 比较对象身份，小整数缓存是 CPython 实现细节，大整数会失效。"""
    x = int("1000")
    y = int("1000")
    return x is y


def is_vs_eq_good() -> bool:
    return 1000 == 1000


def shallow_copy_bad() -> list[list[int]]:
    """坑：list.copy() 只复制外层，内层列表仍然共享。"""
    outer = [[1]]
    copied = outer.copy()
    copied[0].append(2)
    return outer


def shallow_copy_good() -> list[list[int]]:
    import copy

    outer = [[1]]
    copied = copy.deepcopy(outer)
    copied[0].append(2)
    return outer


def bare_except_bad() -> str:
    """坑：裸 except 连 KeyboardInterrupt / SystemExit 都吞掉。"""
    try:
        return str(1 / 0)
    except:  # noqa: E722
        return "swallowed"


def bare_except_good() -> str:
    try:
        return str(1 / 0)
    except ZeroDivisionError as exc:
        return f"handled: {exc}"

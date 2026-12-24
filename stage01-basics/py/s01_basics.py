"""变量、集合、控制流、函数 —— 给 C# / Go 开发者的速览。

运行：uv run python stage01-basics/py/s01_basics.py
"""

# ---- 模块级：只放常量和函数定义，运行逻辑写在 main() 里 ----
API_NAME: str = "godemo"  # 类型注解只是给 IDE / mypy 看的，解释器不强制


def grade(score: int) -> str:
    """if / elif / else：用冒号 + 缩进表示代码块，没有大括号。"""
    if score >= 90:
        return "A"
    elif score >= 60:
        return "B"
    else:
        return "C"


def connect(host: str, port: int = 5432, **options: object) -> str:
    """默认参数 + 关键字参数。f-string ≈ C# 的 $"..." 插值。"""
    return f"{host}:{port} {options}"


def total(*values: int) -> int:
    """*args ≈ C# 的 params int[]。"""
    return sum(values)


def evens(n: int):
    """生成器 ≈ C# 的 yield return / 懒加载的 IEnumerable。"""
    for i in range(n):
        if i % 2 == 0:
            yield i


def main() -> None:
    # 1) 变量：没有声明关键字，名字只是贴在对象上的标签
    count = 10**100  # int 没有上限，不会溢出（Go / C# 会）
    ratio = 0.5  # float：双精度
    flag = True  # 布尔值首字母大写
    nothing = None  # ≈ null，但它是一个真实的对象
    print(API_NAME, count, ratio, flag, nothing is None)

    print(grade(87))

    # 2) 集合：list ≈ List<T>，dict ≈ Dictionary<K,V>，tuple ≈ 值元组，set ≈ HashSet<T>
    names = ["Ada", "Linus", "Ken"]
    scores = {"Ada": 90, "Linus": 80}
    point = (3, 4)
    tags = {"go", "python"}
    print(names, scores, point, tags)

    # 3) 推导式 ≈ LINQ
    short_upper = [n.upper() for n in names if len(n) == 3]  # Where + Select
    squares = {n: n * n for n in range(5)}  # ToDictionary
    print(short_upper, squares)

    # 4) 切片：语法接近 Go 的 s[low:high]，但得到的是新列表（Go 得到的是共享底层数组的视图）
    nums = [0, 1, 2, 3, 4, 5]
    print(nums[1:4], nums[::2], nums[-2:])

    # 5) for ... in ≈ foreach；没有经典 for(;;)，用 range(n) 代替
    for i, name in enumerate(names):  # 带下标遍历
        print(i, name)
    # 并行遍历多个序列；strict=True 时长度不一致会抛 ValueError，strict=False 以短的为准
    for a, b in zip(names, [1, 2, 3], strict=False):
        print(a, b)

    # 6) match-case（3.10+）≈ C# 的 switch 表达式，可以解构
    match point:
        case (0, 0):
            print("origin")
        case (x, y):
            print("point", x, y)

    # 7) 函数调用：位置参数、关键字参数（顺序无关）、展开
    print(connect("db", ssl=True))
    print(connect(port=8080, host="web"))
    print(total(1, 2, 3), total(*[4, 5]))  # * 在这里是"展开"

    # 8) 生成器：惰性求值，遍历时才计算
    print(list(evens(7)), sum(evens(7)))


if __name__ == "__main__":
    main()  # ≈ Go 的 func main() / C# 的 Main：直接运行本文件时才执行

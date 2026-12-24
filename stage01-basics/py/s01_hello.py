"""最小 Python 程序。

对照 C# / Go：
- 不需要 class、package、main 函数；模块顶层代码直接执行。
- 缩进表示代码块（不是大括号）；行尾不需要分号。
- `if __name__ == "__main__":` 让文件既能当脚本运行，又能被 import 而不执行主体。

运行：uv run python stage01-basics/py/s01_hello.py
"""

print("Hello, Python!")

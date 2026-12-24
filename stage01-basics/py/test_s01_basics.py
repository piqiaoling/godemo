"""pytest 入门：测试函数以 test_ 开头，断言直接用 assert。

运行（在仓库根目录）：
    uv run pytest                      # 全部
    uv run pytest -q stage01-basics    # 只跑某个阶段
    uv run pytest -k grade -v          # 按名字过滤
"""

import pytest

from s01_basics import evens, grade, total


# 对照 xUnit 的 [Fact]
def test_grade_pass() -> None:
    assert grade(95) == "A"
    assert grade(87) == "B"


# 对照 [Theory] + [InlineData]：一组输入输出写成表
@pytest.mark.parametrize(
    ("score", "expected"),
    [(100, "A"), (90, "A"), (89, "B"), (60, "B"), (59, "C")],
)
def test_grade_boundaries(score: int, expected: str) -> None:
    assert grade(score) == expected


def test_total_varargs() -> None:
    assert total() == 0
    assert total(1, 2, 3) == 6


def test_evens_is_lazy() -> None:
    assert list(evens(7)) == [0, 2, 4, 6]


# 断言"会抛异常" ≈ C# 的 Assert.Throws
def test_int_parse_error() -> None:
    with pytest.raises(ValueError):
        int("abc")

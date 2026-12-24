from pathlib import Path

from s02_iters import add, count_calls, iter_lines


def test_iter_lines_does_not_load_all(tmp_path: Path):
    path = tmp_path / "big.txt"
    path.write_text("a\nb\nc\n", encoding="utf-8")
    it = iter_lines(path)
    assert next(it) == "a"
    assert list(it) == ["b", "c"]


def test_count_calls_preserves_metadata():
    assert add.__name__ == "add"
    add.calls = 0
    assert add(2, 3) == 5
    assert add(4, 6) == 10
    assert add.calls == 2

    @count_calls
    def greet(name: str) -> str:
        return f"hi {name}"

    assert greet.__name__ == "greet"
    assert greet("Go") == "hi Go"
    assert greet.calls == 1

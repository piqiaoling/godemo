from s09_pitfalls.pitfalls import (
    append_bad,
    append_good,
    bare_except_bad,
    bare_except_good,
    is_vs_eq_bad,
    is_vs_eq_good,
    late_binding_bad,
    late_binding_good,
    shallow_copy_bad,
    shallow_copy_good,
)


def test_mutable_default():
    assert append_bad(1) == [1]
    assert append_bad(2) == [1, 2]  # 共享了默认列表
    assert append_good(1) == [1]
    assert append_good(2) == [2]


def test_late_binding():
    assert late_binding_bad() == [2, 2, 2]
    assert late_binding_good() == [0, 1, 2]


def test_is_vs_eq():
    assert is_vs_eq_bad() is False
    assert is_vs_eq_good() is True


def test_shallow_copy():
    assert shallow_copy_bad() == [[1, 2]]
    assert shallow_copy_good() == [[1]]


def test_bare_except():
    assert bare_except_bad() == "swallowed"
    assert bare_except_good().startswith("handled:")

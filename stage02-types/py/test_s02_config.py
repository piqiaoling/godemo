import pytest

from s02_config import ParseError, parse


@pytest.mark.parametrize(
    ("text", "expected"),
    [
        (
            "# 注释\nname = godemo\nport=8080\nempty =\n",
            {"name": "godemo", "port": "8080", "empty": ""},
        ),
        ("", {}),
        ("# a\n  # b\n", {}),
    ],
)
def test_parse(text: str, expected: dict[str, str]):
    assert parse(text) == expected


def test_parse_error_has_line_number():
    with pytest.raises(ParseError) as exc_info:
        parse("# 注释\nname = godemo\nbad line\n")
    assert exc_info.value.line == 3

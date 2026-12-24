"""M1 的 Python 对照版：解析 key = value 配置文本。"""

from dataclasses import dataclass


@dataclass(frozen=True)
class ParseError(Exception):
    line: int
    text: str

    def __str__(self) -> str:
        return f"第 {self.line} 行非法: {self.text!r}"


def parse(text: str) -> dict[str, str]:
    result: dict[str, str] = {}
    for lineno, raw in enumerate(text.splitlines(), start=1):
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        key, sep, value = line.partition("=")
        if not sep:
            raise ParseError(line=lineno, text=line)
        result[key.strip()] = value.strip()
    return result


if __name__ == "__main__":
    sample = "# 注释\nname = godemo\nport=8080\nempty =\n"
    print(parse(sample))

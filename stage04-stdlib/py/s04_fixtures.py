"""pytest fixture 练习对象：作用域、依赖、yield 清理与 monkeypatch。"""

from dataclasses import dataclass, field


@dataclass
class Resource:
    name: str
    opened: bool = False
    log: list[str] = field(default_factory=list)

    def open(self) -> None:
        self.opened = True
        self.log.append("open")

    def close(self) -> None:
        self.opened = False
        self.log.append("close")


def read_greeting(base_url: str) -> str:
    """从环境变量风格的基址拼接问候语，便于用 monkeypatch 替换。"""
    return f"{base_url}/hello"

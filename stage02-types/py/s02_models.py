"""Pydantic 用户模型：字段校验、可选字段与 JSON Schema。"""

from pydantic import BaseModel, Field, field_validator


class User(BaseModel):
    name: str = Field(min_length=1)
    email: str
    age: int | None = Field(default=None, ge=0, le=150)
    active: bool = False

    @field_validator("email")
    @classmethod
    def check_email(cls, value: str) -> str:
        if "@" not in value:
            raise ValueError("邮箱格式不正确")
        return value.strip().lower()


def parse_user(data: dict[str, object]) -> User:
    return User.model_validate(data)


if __name__ == "__main__":
    print(User.model_json_schema(indent=2))

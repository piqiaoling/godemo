"""Pydantic 请求与响应模型。"""

from datetime import UTC, datetime

from pydantic import BaseModel, EmailStr, Field


class RegisterReq(BaseModel):
    email: EmailStr
    name: str = Field(min_length=1)
    password: str = Field(min_length=6)


class LoginReq(BaseModel):
    email: EmailStr
    password: str = Field(min_length=1)


class UserOut(BaseModel):
    id: int
    email: str
    name: str


class LoginOut(BaseModel):
    token: str
    user: UserOut


class TaskCreate(BaseModel):
    title: str = Field(min_length=1)
    description: str = ""
    status: str = "todo"
    priority: int = 0
    due_at: datetime | None = None
    tags: list[str] = Field(default_factory=list)


class TaskPatch(BaseModel):
    """用 model_fields_set 区分"字段未传"与"显式传了 null"。"""

    title: str | None = None
    description: str | None = None
    status: str | None = None
    priority: int | None = None
    due_at: datetime | None = None
    tags: list[str] | None = None


class TaskOut(BaseModel):
    id: int
    title: str
    description: str
    status: str
    priority: int
    due_at: datetime | None = None
    tags: list[str]
    created_at: datetime
    updated_at: datetime


class PageOut(BaseModel):
    items: list[TaskOut]
    total: int
    page: int
    page_size: int


class StatsOut(BaseModel):
    completed_today: int
    overdue: int


def as_utc(value: datetime) -> datetime:
    return value.replace(tzinfo=UTC) if value.tzinfo is None else value

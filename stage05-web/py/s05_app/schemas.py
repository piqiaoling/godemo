"""FastAPI 请求与响应模型。"""

from pydantic import BaseModel, Field


class TodoCreate(BaseModel):
    title: str = Field(min_length=1)


class TodoOut(BaseModel):
    id: int
    title: str
    done: bool = False

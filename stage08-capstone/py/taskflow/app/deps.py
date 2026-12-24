"""FastAPI 依赖注入：服务与当前用户。"""

from typing import Annotated

from fastapi import Depends, Request

from taskflow.app.errors import unauthorized
from taskflow.app.schemas import UserOut
from taskflow.app.service import TaskService


def get_service(request: Request) -> TaskService:
    service: TaskService = request.app.state.service
    return service


ServiceDep = Annotated[TaskService, Depends(get_service)]


def get_current_user(request: Request, service: ServiceDep) -> UserOut:
    header = request.headers.get("Authorization", "")
    if not header.startswith("Bearer "):
        raise unauthorized()
    return service.current_user(header.removeprefix("Bearer "))


CurrentUser = Annotated[UserOut, Depends(get_current_user)]

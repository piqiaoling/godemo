"""任务 CRUD、分页筛选。"""

from fastapi import APIRouter

from taskflow.app.deps import CurrentUser, ServiceDep
from taskflow.app.schemas import PageOut, TaskCreate, TaskOut, TaskPatch

router = APIRouter(prefix="/api/v1/tasks", tags=["tasks"])


@router.get("", response_model=PageOut)
def list_tasks(
    service: ServiceDep,
    user: CurrentUser,
    page: int = 1,
    page_size: int = 20,
    status: str | None = None,
    tag: str | None = None,
    sort: str | None = None,
) -> PageOut:
    return service.list_tasks(
        user.id, status=status, tag=tag, sort=sort, page=page, page_size=page_size
    )


@router.post("", response_model=TaskOut, status_code=201)
def create_task(body: TaskCreate, service: ServiceDep, user: CurrentUser) -> TaskOut:
    return service.create_task(user.id, body)


@router.get("/{task_id}", response_model=TaskOut)
def get_task(task_id: int, service: ServiceDep, user: CurrentUser) -> TaskOut:
    return service.get_task(user.id, task_id)


@router.patch("/{task_id}", response_model=TaskOut)
def update_task(task_id: int, body: TaskPatch, service: ServiceDep, user: CurrentUser) -> TaskOut:
    return service.update_task(user.id, task_id, body)


@router.delete("/{task_id}", status_code=204)
def delete_task(task_id: int, service: ServiceDep, user: CurrentUser) -> None:
    service.delete_task(user.id, task_id)

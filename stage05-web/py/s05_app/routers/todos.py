"""Todo 路由，与 Go 版 ex01 接口一致。"""

from typing import Annotated

from fastapi import APIRouter, Depends, HTTPException, status

from s05_app.deps import TodoStore, get_store
from s05_app.schemas import TodoCreate, TodoOut

StoreDep = Annotated[TodoStore, Depends(get_store)]
router = APIRouter(prefix="/api/v1/todos", tags=["todos"])


def not_found() -> HTTPException:
    return HTTPException(status_code=404, detail={"code": "NOT_FOUND", "message": "todo not found"})


@router.get("", response_model=list[TodoOut])
def list_todos(store: StoreDep) -> list[TodoOut]:
    return store.list()


@router.post("", response_model=TodoOut, status_code=status.HTTP_201_CREATED)
def create_todo(body: TodoCreate, store: StoreDep) -> TodoOut:
    return store.create(body.title.strip())


@router.get("/{item_id}", response_model=TodoOut)
def get_todo(item_id: int, store: StoreDep) -> TodoOut:
    item = store.get(item_id)
    if item is None:
        raise not_found()
    return item


@router.delete("/{item_id}", status_code=status.HTTP_204_NO_CONTENT)
def delete_todo(item_id: int, store: StoreDep) -> None:
    if not store.delete(item_id):
        raise not_found()

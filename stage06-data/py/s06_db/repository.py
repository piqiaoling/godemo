"""Todo 仓储：SQLAlchemy 2.0 风格，使用 Session 显式提交。"""

from sqlalchemy import select
from sqlalchemy.orm import Session

from s06_db.models import Todo


class TodoRepository:
    def __init__(self, session: Session) -> None:
        self.session = session

    def add(self, title: str) -> Todo:
        todo = Todo(title=title)
        self.session.add(todo)
        self.session.commit()
        self.session.refresh(todo)
        return todo

    def get(self, todo_id: int) -> Todo | None:
        return self.session.get(Todo, todo_id)

    def list(self) -> list[Todo]:
        return list(self.session.scalars(select(Todo).order_by(Todo.id)))

    def set_done(self, todo_id: int, done: bool) -> Todo | None:
        todo = self.session.get(Todo, todo_id)
        if todo is None:
            return None
        todo.done = done
        self.session.commit()
        return todo

    def delete(self, todo_id: int) -> bool:
        todo = self.session.get(Todo, todo_id)
        if todo is None:
            return False
        self.session.delete(todo)
        self.session.commit()
        return True

"""数据访问层：SQLAlchemy 2.0，显式事务边界。"""

from sqlalchemy import select
from sqlalchemy.exc import IntegrityError
from sqlalchemy.orm import Session, selectinload

from taskflow.app.errors import conflict
from taskflow.app.models import (
    STATUS_COMPLETED,
    Notification,
    Tag,
    Task,
    User,
    utcnow,
)
from taskflow.app.schemas import TaskCreate, TaskPatch, as_utc


class TaskRepo:
    def __init__(self, session: Session) -> None:
        self.session = session

    def create_user(self, email: str, name: str, password_hash: str) -> User:
        user = User(email=email.lower(), name=name, password_hash=password_hash)
        self.session.add(user)
        try:
            self.session.commit()
        except IntegrityError as exc:
            self.session.rollback()
            raise conflict() from exc
        self.session.refresh(user)
        return user

    def get_user_by_email(self, email: str) -> User | None:
        return self.session.scalar(select(User).where(User.email == email.lower()))

    def get_user_by_id(self, user_id: int) -> User | None:
        return self.session.get(User, user_id)

    def _set_tags(self, task: Task, names: list[str]) -> None:
        seen: set[str] = set()
        tags: list[Tag] = []
        for raw in names:
            name = raw.strip()
            if not name or name in seen:
                continue
            seen.add(name)
            tag = self.session.scalar(
                select(Tag).where(Tag.user_id == task.user_id, Tag.name == name)
            )
            if tag is None:
                tag = Tag(user_id=task.user_id, name=name)
                self.session.add(tag)
                self.session.flush()
            tags.append(tag)
        task.tags = tags

    def create_task(self, user_id: int, data: TaskCreate) -> Task:
        now = utcnow()
        status = data.status or "todo"
        task = Task(
            user_id=user_id,
            title=data.title.strip(),
            description=data.description,
            status=status,
            priority=data.priority,
            due_at=as_utc(data.due_at) if data.due_at else None,
            completed_at=now if status == STATUS_COMPLETED else None,
            created_at=now,
            updated_at=now,
        )
        self.session.add(task)
        self.session.flush()
        self._set_tags(task, data.tags)
        self.session.commit()
        self.session.refresh(task)
        return task

    def get_task(self, user_id: int, task_id: int) -> Task | None:
        return self.session.scalar(
            select(Task)
            .options(selectinload(Task.tags))
            .where(Task.id == task_id, Task.user_id == user_id)
        )

    def list_tasks(
        self,
        user_id: int,
        *,
        status: str | None = None,
        tag: str | None = None,
        sort: str | None = None,
        page: int = 1,
        page_size: int = 20,
    ) -> tuple[list[Task], int]:
        stmt = select(Task).options(selectinload(Task.tags)).where(Task.user_id == user_id)
        if status:
            stmt = stmt.where(Task.status == status)
        if tag:
            stmt = stmt.where(Task.tags.any(Tag.name == tag))
        total = len(self.session.scalars(stmt).all())
        order = {
            "priority": (Task.priority.desc(), Task.id.desc()),
            "due_at": (Task.due_at.asc(), Task.id.desc()),
        }.get(sort or "", (Task.id.desc(),))
        stmt = stmt.order_by(*order).offset((page - 1) * page_size).limit(page_size)
        return list(self.session.scalars(stmt).all()), total

    def update_task(self, user_id: int, task_id: int, patch: TaskPatch) -> Task | None:
        task = self.get_task(user_id, task_id)
        if task is None:
            return None
        fields = patch.model_fields_set
        if "title" in fields and patch.title is not None:
            task.title = patch.title.strip()
        if "description" in fields and patch.description is not None:
            task.description = patch.description
        if "status" in fields and patch.status is not None:
            task.status = patch.status
            if patch.status == STATUS_COMPLETED:
                task.completed_at = utcnow()
        if "priority" in fields and patch.priority is not None:
            task.priority = patch.priority
        if "due_at" in fields:
            task.due_at = as_utc(patch.due_at) if patch.due_at else None
        if "tags" in fields and patch.tags is not None:
            self._set_tags(task, patch.tags)
        task.updated_at = utcnow()
        self.session.commit()
        self.session.refresh(task)
        return task

    def delete_task(self, user_id: int, task_id: int) -> bool:
        task = self.get_task(user_id, task_id)
        if task is None:
            return False
        self.session.delete(task)
        self.session.commit()
        return True

    def user_tasks_for_stats(self, user_id: int) -> list[Task]:
        return list(self.session.scalars(select(Task).where(Task.user_id == user_id)).all())

    def create_notification(self, user_id: int, task_id: int, message: str) -> None:
        self.session.add(Notification(user_id=user_id, task_id=task_id, message=message))
        self.session.commit()

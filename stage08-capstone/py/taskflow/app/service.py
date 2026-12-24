"""业务逻辑层：仓储调用、统计缓存与领域事件发布。"""

import threading
import time
from collections.abc import Callable
from datetime import UTC, datetime

from sqlalchemy.orm import Session

from taskflow.app.auth import check_password, create_token, hash_password, parse_token
from taskflow.app.config import Settings
from taskflow.app.errors import bad_request, not_found, unauthorized
from taskflow.app.events import Event, EventBus
from taskflow.app.models import STATUS_COMPLETED, Task
from taskflow.app.repository import TaskRepo
from taskflow.app.schemas import (
    LoginOut,
    LoginReq,
    PageOut,
    RegisterReq,
    StatsOut,
    TaskCreate,
    TaskOut,
    TaskPatch,
    UserOut,
    as_utc,
)

VALID_STATUS = {"todo", "in_progress", STATUS_COMPLETED}


def task_to_out(task: Task) -> TaskOut:
    return TaskOut(
        id=task.id,
        title=task.title,
        description=task.description,
        status=task.status,
        priority=task.priority,
        due_at=task.due_at,
        tags=sorted(t.name for t in task.tags),
        created_at=task.created_at,
        updated_at=task.updated_at,
    )


class TaskService:
    def __init__(
        self,
        session_factory: Callable[[], Session],
        bus: EventBus,
        cfg: Settings,
    ) -> None:
        self._factory = session_factory
        self._bus = bus
        self._cfg = cfg
        self._lock = threading.Lock()
        self._stats_cache: dict[int, tuple[StatsOut, float]] = {}

    def _invalidate(self, user_id: int) -> None:
        with self._lock:
            self._stats_cache.pop(user_id, None)

    def register(self, req: RegisterReq) -> UserOut:
        with self._factory() as session:
            repo = TaskRepo(session)
            user = repo.create_user(req.email, req.name, hash_password(req.password))
            return UserOut(id=user.id, email=user.email, name=user.name)

    def login(self, req: LoginReq) -> LoginOut:
        with self._factory() as session:
            user = TaskRepo(session).get_user_by_email(req.email)
            if user is None or not check_password(user.password_hash, req.password):
                raise unauthorized()
            token = create_token(self._cfg.jwt_secret, user.id, self._cfg.token_ttl_hours)
            return LoginOut(token=token, user=UserOut(id=user.id, email=user.email, name=user.name))

    def current_user(self, token: str) -> UserOut:
        uid = parse_token(self._cfg.jwt_secret, token)
        with self._factory() as session:
            user = TaskRepo(session).get_user_by_id(uid)
            if user is None:
                raise unauthorized()
            return UserOut(id=user.id, email=user.email, name=user.name)

    def create_task(self, user_id: int, data: TaskCreate) -> TaskOut:
        if data.status and data.status not in VALID_STATUS:
            raise bad_request("非法状态")
        with self._factory() as session:
            task = TaskRepo(session).create_task(user_id, data)
            out = task_to_out(task)
        self._invalidate(user_id)
        if out.status == STATUS_COMPLETED:
            self._bus.publish(Event("task.completed", user_id, out.id, out.title))
        return out

    def get_task(self, user_id: int, task_id: int) -> TaskOut:
        with self._factory() as session:
            task = TaskRepo(session).get_task(user_id, task_id)
            if task is None:
                raise not_found()
            return task_to_out(task)

    def list_tasks(
        self,
        user_id: int,
        *,
        status: str | None = None,
        tag: str | None = None,
        sort: str | None = None,
        page: int = 1,
        page_size: int = 20,
    ) -> PageOut:
        if status and status not in VALID_STATUS:
            raise bad_request("非法状态")
        page = max(1, page)
        page_size = min(100, max(1, page_size))
        with self._factory() as session:
            items, total = TaskRepo(session).list_tasks(
                user_id, status=status, tag=tag, sort=sort, page=page, page_size=page_size
            )
            return PageOut(
                items=[task_to_out(t) for t in items],
                total=total,
                page=page,
                page_size=page_size,
            )

    def update_task(self, user_id: int, task_id: int, patch: TaskPatch) -> TaskOut:
        if patch.status is not None and patch.status not in VALID_STATUS:
            raise bad_request("非法状态")
        if "title" in patch.model_fields_set and (patch.title is None or not patch.title.strip()):
            raise bad_request("标题不能为空")
        with self._factory() as session:
            task = TaskRepo(session).update_task(user_id, task_id, patch)
            if task is None:
                raise not_found()
            out = task_to_out(task)
        self._invalidate(user_id)
        if patch.status == STATUS_COMPLETED:
            self._bus.publish(Event("task.completed", user_id, out.id, out.title))
        return out

    def delete_task(self, user_id: int, task_id: int) -> None:
        with self._factory() as session:
            if not TaskRepo(session).delete_task(user_id, task_id):
                raise not_found()
        self._invalidate(user_id)

    def stats(self, user_id: int) -> StatsOut:
        now = time.monotonic()
        with self._lock:
            cached = self._stats_cache.get(user_id)
            if cached is not None and cached[1] > now:
                return cached[0]
        with self._factory() as session:
            tasks = TaskRepo(session).user_tasks_for_stats(user_id)
            today = datetime.now(UTC).date()
            completed_today = sum(
                1
                for t in tasks
                if t.status == STATUS_COMPLETED
                and t.completed_at is not None
                and as_utc(t.completed_at).date() == today
            )
            overdue = sum(
                1
                for t in tasks
                if t.status != STATUS_COMPLETED
                and t.due_at is not None
                and as_utc(t.due_at) < datetime.now(UTC)
            )
            out = StatsOut(completed_today=completed_today, overdue=overdue)
        with self._lock:
            self._stats_cache[user_id] = (out, now + self._cfg.stats_cache_ttl)
        return out

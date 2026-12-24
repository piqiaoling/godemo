"""事件消费者：把任务完成事件写成通知记录。"""

from sqlalchemy.orm import Session

from taskflow.app.events import Event
from taskflow.app.repository import TaskRepo


def create_notification(session: Session, event: Event) -> None:
    TaskRepo(session).create_notification(
        event.user_id, event.task_id, f"任务 {event.task_id} ({event.title}) 已完成"
    )

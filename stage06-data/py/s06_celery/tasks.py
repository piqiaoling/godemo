"""Celery 应用与定时任务。

启动 worker:
    uv run celery -A s06_celery.tasks.celery_app worker --loglevel=info
启动 beat:
    uv run celery -A s06_celery.tasks.celery_app beat --loglevel=info
"""

from celery import Celery
from celery.schedules import crontab

celery_app = Celery(
    "godemo",
    broker="redis://127.0.0.1:6379/0",
    backend="redis://127.0.0.1:6379/1",
)
celery_app.conf.beat_schedule = {
    "daily-report": {
        "task": "s06_celery.tasks.send_email",
        "schedule": crontab(hour=9, minute=0),
        "args": ("daily-report@example.com", "每日报告"),
    },
}
celery_app.conf.timezone = "UTC"


@celery_app.task(name="s06_celery.tasks.send_email")
def send_email(to: str, subject: str) -> str:
    return f"sent {subject!r} to {to}"

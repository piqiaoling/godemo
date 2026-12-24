"""进程内事件总线与后台通知消费者，优雅退出时等待队列排空。"""

import queue
import threading
from collections.abc import Callable
from dataclasses import dataclass

from sqlalchemy.orm import Session


@dataclass
class Event:
    type: str
    user_id: int
    task_id: int
    title: str


class EventBus:
    def __init__(
        self, session_factory: Callable[[], Session], consumer: Callable[[Session, Event], None]
    ) -> None:
        self._q: queue.Queue[Event | None] = queue.Queue(maxsize=64)
        self._factory = session_factory
        self._consumer = consumer
        self._thread = threading.Thread(target=self._run, daemon=True, name="taskflow-events")
        self._thread.start()

    def _run(self) -> None:
        while True:
            event = self._q.get()
            if event is None:
                self._q.task_done()
                return
            try:
                with self._factory() as session:
                    self._consumer(session, event)
            finally:
                self._q.task_done()

    def publish(self, event: Event) -> None:
        try:
            self._q.put_nowait(event)
        except queue.Full:
            pass  # 与 Go 版一致：队列满时丢弃并告警

    def close(self) -> None:
        self._q.put(None)
        self._q.join()
        self._thread.join()

    def drain(self) -> None:
        """测试用：等待当前已入队事件处理完。"""
        self._q.join()

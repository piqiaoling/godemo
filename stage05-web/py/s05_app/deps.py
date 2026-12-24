"""依赖注入：共享的线程安全存储。"""

import threading

from s05_app.schemas import TodoOut


class TodoStore:
    def __init__(self) -> None:
        self._lock = threading.Lock()
        self._next_id = 0
        self._items: dict[int, TodoOut] = {}

    def list(self) -> list[TodoOut]:
        with self._lock:
            return list(self._items.values())

    def create(self, title: str) -> TodoOut:
        with self._lock:
            self._next_id += 1
            item = TodoOut(id=self._next_id, title=title)
            self._items[item.id] = item
            return item

    def get(self, item_id: int) -> TodoOut | None:
        with self._lock:
            return self._items.get(item_id)

    def delete(self, item_id: int) -> bool:
        with self._lock:
            return self._items.pop(item_id, None) is not None


store = TodoStore()


def get_store() -> TodoStore:
    return store

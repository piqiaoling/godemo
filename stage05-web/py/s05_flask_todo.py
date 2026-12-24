"""Flask 版 Todo API：Blueprint + 工厂函数，接口与 Go 版一致。"""

import threading

from flask import Blueprint, Flask, jsonify, request

bp = Blueprint("todos", __name__, url_prefix="/api/v1/todos")


class TodoStore:
    def __init__(self) -> None:
        self._lock = threading.Lock()
        self._next_id = 0
        self._items: dict[int, dict[str, object]] = {}

    def list(self) -> list[dict[str, object]]:
        with self._lock:
            return list(self._items.values())

    def create(self, title: str) -> dict[str, object]:
        with self._lock:
            self._next_id += 1
            item: dict[str, object] = {"id": self._next_id, "title": title, "done": False}
            self._items[self._next_id] = item
            return item

    def get(self, item_id: int) -> dict[str, object] | None:
        with self._lock:
            return self._items.get(item_id)

    def delete(self, item_id: int) -> bool:
        with self._lock:
            return self._items.pop(item_id, None) is not None


@bp.get("")
def list_todos():
    return jsonify(current_app_store().list())


@bp.post("")
def create_todo():
    data = request.get_json(silent=True) or {}
    title = data.get("title")
    if not isinstance(title, str) or not title.strip():
        return jsonify({"code": "BAD_REQUEST", "message": "title is required"}), 400
    return jsonify(current_app_store().create(title.strip())), 201


@bp.get("/<int:item_id>")
def get_todo(item_id: int):
    item = current_app_store().get(item_id)
    if item is None:
        return jsonify({"code": "NOT_FOUND", "message": "todo not found"}), 404
    return jsonify(item)


@bp.delete("/<int:item_id>")
def delete_todo(item_id: int):
    if not current_app_store().delete(item_id):
        return jsonify({"code": "NOT_FOUND", "message": "todo not found"}), 404
    return "", 204


def current_app_store() -> TodoStore:
    from flask import current_app

    store: TodoStore = current_app.extensions["todo_store"]
    return store


def create_app() -> Flask:
    app = Flask(__name__)
    app.extensions["todo_store"] = TodoStore()
    app.register_blueprint(bp)
    return app


if __name__ == "__main__":
    create_app().run(port=8080)

"""只用标准库 http.server 实现的 Todo API，对照 Go 版 ex01。"""

import json
import re
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from typing import Any

_ID_RE = re.compile(r"^/todos/(\d+)$")


class TodoStore:
    def __init__(self) -> None:
        self._lock = threading.Lock()
        self._next_id = 0
        self._items: dict[int, dict[str, Any]] = {}

    def list(self) -> list[dict[str, Any]]:
        with self._lock:
            return list(self._items.values())

    def create(self, title: str) -> dict[str, Any]:
        with self._lock:
            self._next_id += 1
            item: dict[str, Any] = {"id": self._next_id, "title": title, "done": False}
            self._items[item["id"]] = item
            return item

    def get(self, item_id: int) -> dict[str, Any] | None:
        with self._lock:
            return self._items.get(item_id)

    def delete(self, item_id: int) -> bool:
        with self._lock:
            return self._items.pop(item_id, None) is not None


class TodoHandler(BaseHTTPRequestHandler):
    store: TodoStore

    def log_message(self, fmt: str, *args: Any) -> None:
        return

    def _send(self, status: int, payload: Any = None) -> None:
        self.send_response(status)
        if payload is not None:
            body = json.dumps(payload).encode("utf-8")
            self.send_header("Content-Type", "application/json; charset=utf-8")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)
        else:
            self.send_header("Content-Length", "0")
            self.end_headers()

    def _body(self) -> dict[str, Any]:
        length = int(self.headers.get("Content-Length", "0"))
        return json.loads(self.rfile.read(length))

    def do_GET(self) -> None:
        if self.path == "/todos":
            self._send(200, self.store.list())
            return
        m = _ID_RE.match(self.path)
        if m:
            item = self.store.get(int(m.group(1)))
            if item is None:
                self._send(404, {"error": "not found"})
            else:
                self._send(200, item)
            return
        self._send(404, {"error": "not found"})

    def do_POST(self) -> None:
        if self.path != "/todos":
            self._send(404, {"error": "not found"})
            return
        try:
            data = self._body()
            title = data["title"]
            if not isinstance(title, str) or not title.strip():
                raise ValueError("title is required")
        except (ValueError, KeyError, json.JSONDecodeError):
            self._send(400, {"error": "invalid body"})
            return
        self._send(201, self.store.create(title.strip()))

    def do_DELETE(self) -> None:
        m = _ID_RE.match(self.path)
        if m and self.store.delete(int(m.group(1))):
            self._send(204)
        else:
            self._send(404, {"error": "not found"})


def make_server() -> ThreadingHTTPServer:
    store = TodoStore()

    class BoundHandler(TodoHandler):
        pass

    BoundHandler.store = store
    return ThreadingHTTPServer(("127.0.0.1", 0), BoundHandler)


if __name__ == "__main__":
    server = make_server()
    print("listening on", server.server_address)
    server.serve_forever()

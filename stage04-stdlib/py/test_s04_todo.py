import json
import threading

import httpx2
import pytest

from s04_todo import make_server


@pytest.fixture
def base_url():
    server = make_server()
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    yield f"http://127.0.0.1:{server.server_port}"
    server.shutdown()
    server.server_close()
    thread.join()


def test_todo_api(base_url: str):
    with httpx2.Client(base_url=base_url) as client:
        assert client.get("/todos").json() == []
        assert client.post("/todos", json={"title": ""}).status_code == 400
        assert client.post("/todos", content=b"{bad").status_code == 400
        resp = client.post("/todos", json={"title": "写 Python"})
        assert resp.status_code == 201
        item = resp.json()
        assert item["id"] == 1
        assert client.get("/todos/1").json() == item
        assert client.get("/todos/99").status_code == 404
        assert client.delete("/todos/1").status_code == 204
        assert client.delete("/todos/1").status_code == 404
        assert json.dumps(client.get("/todos").json()) == "[]"

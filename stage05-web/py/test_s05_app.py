from fastapi.testclient import TestClient

from s05_app.deps import TodoStore, get_store
from s05_app.main import create_app


def make_client() -> TestClient:
    app = create_app()
    store = TodoStore()
    app.dependency_overrides[get_store] = lambda: store
    return TestClient(app)


def test_fastapi_todo_api():
    with make_client() as client:
        assert client.get("/api/v1/todos").json() == []
        assert client.post("/api/v1/todos", json={"title": ""}).status_code == 422
        resp = client.post("/api/v1/todos", json={"title": "FastAPI"})
        assert resp.status_code == 201
        assert resp.headers["X-Request-ID"]
        item = resp.json()
        assert item["id"] == 1
        assert client.get("/api/v1/todos/1").json() == item
        missing = client.get("/api/v1/todos/99")
        assert missing.status_code == 404
        assert missing.json()["code"] == "NOT_FOUND"
        assert client.delete("/api/v1/todos/1").status_code == 204
        assert client.delete("/api/v1/todos/1").status_code == 404

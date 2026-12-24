"""与 Go 版 TestContract 一一对应的契约测试。"""

from collections.abc import Iterator

import pytest
from fastapi.testclient import TestClient

from taskflow.app.config import Settings
from taskflow.app.main import create_app


@pytest.fixture
def client() -> Iterator[TestClient]:
    cfg = Settings(login_rate_per_second=50)
    app = create_app("sqlite://", cfg)
    with TestClient(app) as c:
        yield c


def test_contract(client: TestClient) -> None:
    assert client.get("/healthz").text == "ok"
    assert client.get("/api/v1/me").status_code == 401

    assert (
        client.post(
            "/api/v1/auth/register", json={"email": "bad", "name": "A", "password": "123456"}
        ).status_code
        == 400
    )
    assert (
        client.post(
            "/api/v1/auth/register",
            json={"email": "a@b.com", "name": "Alice", "password": "123456"},
        ).status_code
        == 201
    )
    assert (
        client.post(
            "/api/v1/auth/register",
            json={"email": "a@b.com", "name": "Alice", "password": "123456"},
        ).status_code
        == 409
    )
    assert (
        client.post(
            "/api/v1/auth/login", json={"email": "a@b.com", "password": "wrong"}
        ).status_code
        == 401
    )

    login = client.post("/api/v1/auth/login", json={"email": "a@b.com", "password": "123456"})
    assert login.status_code == 200
    token = login.json()["token"]
    assert token
    headers = {"Authorization": f"Bearer {token}"}

    me = client.get("/api/v1/me", headers=headers)
    assert me.status_code == 200
    assert me.json()["email"] == "a@b.com"

    assert client.post("/api/v1/tasks", headers=headers, json={"title": ""}).status_code == 400
    created = client.post(
        "/api/v1/tasks",
        headers=headers,
        json={"title": "写契约测试", "description": "详细", "priority": 2, "tags": ["work", "go"]},
    )
    assert created.status_code == 201
    task = created.json()
    assert task["id"] == 1
    assert len(task["tags"]) == 2

    assert client.get("/api/v1/tasks/1", headers=headers).status_code == 200
    assert client.get("/api/v1/tasks/999", headers=headers).status_code == 404

    patched = client.patch(
        "/api/v1/tasks/1", headers=headers, json={"status": "completed", "tags": ["work"]}
    )
    assert patched.status_code == 200
    assert patched.json()["status"] == "completed"
    assert patched.json()["tags"] == ["work"]

    listed = client.get(
        "/api/v1/tasks?status=completed&tag=work&page=1&page_size=10", headers=headers
    )
    assert listed.status_code == 200
    assert listed.json()["total"] == 1
    assert client.get("/api/v1/tasks?tag=nonexistent", headers=headers).json()["total"] == 0

    assert client.get("/api/v1/stats", headers=headers).json() == {
        "completed_today": 1,
        "overdue": 0,
    }

    # 用户隔离
    client.post(
        "/api/v1/auth/register", json={"email": "b@b.com", "name": "Bob", "password": "123456"}
    )
    token2 = client.post(
        "/api/v1/auth/login", json={"email": "b@b.com", "password": "123456"}
    ).json()["token"]
    assert (
        client.get("/api/v1/tasks/1", headers={"Authorization": f"Bearer {token2}"}).status_code
        == 404
    )

    assert client.delete("/api/v1/tasks/1", headers=headers).status_code == 204
    assert client.delete("/api/v1/tasks/1", headers=headers).status_code == 404
    assert "taskflow_http_requests_total" in client.get("/metrics").text

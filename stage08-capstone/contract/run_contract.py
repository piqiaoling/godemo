"""两版共用的 HTTP 契约测试：uv run python stage08-capstone/contract/run_contract.py http://127.0.0.1:8080"""

import sys

import httpx2


def run(base_url: str) -> None:
    with httpx2.Client(base_url=base_url.rstrip("/"), timeout=10.0) as c:
        assert c.get("/healthz").text == "ok"
        assert c.get("/api/v1/me").status_code == 401

        assert (
            c.post(
                "/api/v1/auth/register", json={"email": "bad", "name": "A", "password": "123456"}
            ).status_code
            == 400
        )
        assert (
            c.post(
                "/api/v1/auth/register",
                json={"email": "a@b.com", "name": "Alice", "password": "123456"},
            ).status_code
            == 201
        )
        assert (
            c.post(
                "/api/v1/auth/register",
                json={"email": "a@b.com", "name": "Alice", "password": "123456"},
            ).status_code
            == 409
        )
        assert (
            c.post("/api/v1/auth/login", json={"email": "a@b.com", "password": "wrong"}).status_code
            == 401
        )

        login = c.post("/api/v1/auth/login", json={"email": "a@b.com", "password": "123456"})
        assert login.status_code == 200
        headers = {"Authorization": "Bearer " + login.json()["token"]}
        assert c.get("/api/v1/me", headers=headers).json()["email"] == "a@b.com"

        assert c.post("/api/v1/tasks", headers=headers, json={"title": ""}).status_code == 400
        created = c.post(
            "/api/v1/tasks",
            headers=headers,
            json={"title": "契约", "description": "d", "priority": 2, "tags": ["work", "go"]},
        )
        assert created.status_code == 201
        task_id = created.json()["id"]
        assert len(created.json()["tags"]) == 2

        assert c.get(f"/api/v1/tasks/{task_id}", headers=headers).status_code == 200
        assert c.get("/api/v1/tasks/9999", headers=headers).status_code == 404
        patched = c.patch(
            f"/api/v1/tasks/{task_id}",
            headers=headers,
            json={"status": "completed", "tags": ["work"]},
        )
        assert patched.status_code == 200
        assert patched.json()["tags"] == ["work"]
        assert (
            c.get("/api/v1/tasks?status=completed&tag=work", headers=headers).json()["total"] == 1
        )
        assert c.get("/api/v1/stats", headers=headers).json()["completed_today"] == 1
        assert c.delete(f"/api/v1/tasks/{task_id}", headers=headers).status_code == 204
        assert c.delete(f"/api/v1/tasks/{task_id}", headers=headers).status_code == 404
        assert "taskflow_http_requests_total" in c.get("/metrics").text
    print("契约测试通过:", base_url)


if __name__ == "__main__":
    run(sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:8080")

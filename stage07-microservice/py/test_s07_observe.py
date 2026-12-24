from fastapi.testclient import TestClient

from s07_observe.app import create_app


def test_health_and_metrics():
    with TestClient(create_app()) as client:
        assert client.get("/healthz").json() == {"status": "ok"}
        assert client.get("/readyz").json() == {"status": "ready"}
        resp = client.get("/todos/42")
        assert resp.status_code == 200
        assert resp.headers["X-Request-ID"]
        metrics = client.get("/metrics").text
        assert 'route="/todos/{item_id}"' in metrics
        assert 'route="/todos/42"' not in metrics

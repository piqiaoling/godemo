from s05_flask_todo import create_app


def test_flask_todo_api():
    app = create_app()
    with app.test_client() as client:
        assert client.get("/api/v1/todos").json == []
        assert client.post("/api/v1/todos", json={"title": ""}).status_code == 400
        resp = client.post("/api/v1/todos", json={"title": "Flask"})
        assert resp.status_code == 201
        assert resp.json["id"] == 1
        assert client.get("/api/v1/todos/1").json == resp.json
        assert client.get("/api/v1/todos/99").status_code == 404
        assert client.delete("/api/v1/todos/1").status_code == 204
        assert client.delete("/api/v1/todos/1").status_code == 404

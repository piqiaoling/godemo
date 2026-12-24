from fastapi.testclient import TestClient

from m4_shortlink import create_app


def test_shortlink_api():
    with TestClient(create_app()) as client:
        assert client.post("/links", json={"url": "ftp://bad"}).status_code == 400
        resp = client.post("/links", json={"url": "https://go.dev"})
        assert resp.status_code == 201
        link = resp.json()
        assert len(link["code"]) == 8

        redirect = client.get("/" + link["code"], follow_redirects=False)
        assert redirect.status_code == 302
        assert redirect.headers["location"] == "https://go.dev"

        stats = client.get(f"/links/{link['code']}/stats")
        assert stats.status_code == 200
        assert stats.json()["clicks"] == 1
        assert client.get("/zzzzzzzz").status_code == 404

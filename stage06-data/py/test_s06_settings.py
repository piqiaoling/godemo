import jwt
from fastapi.testclient import TestClient

from s06_settings import Settings, create_app, create_token


def test_settings_and_auth(monkeypatch):
    monkeypatch.setenv("GODEMO_APP_NAME", "test-app")
    cfg = Settings()
    assert cfg.app_name == "test-app"

    with TestClient(create_app(cfg)) as client:
        assert client.get("/me").status_code == 401
        token = create_token(7, cfg)
        assert client.get("/me", headers={"Authorization": f"Bearer {token}"}).json() == {
            "user_id": 7
        }
        bad = client.get("/me", headers={"Authorization": "Bearer not.a.jwt"})
        assert bad.status_code == 401

        # 用不同算法签发的 token 必须被拒绝
        none_like = jwt.encode({"sub": "7"}, cfg.jwt_secret, algorithm="HS384")
        assert (
            client.get("/me", headers={"Authorization": f"Bearer {none_like}"}).status_code == 401
        )

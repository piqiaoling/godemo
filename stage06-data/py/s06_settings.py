"""pydantic-settings 配置 + OAuth2PasswordBearer + pyjwt 认证。"""

from datetime import UTC, datetime, timedelta
from typing import Annotated

import jwt
from fastapi import Depends, FastAPI, HTTPException, status
from fastapi.security import OAuth2PasswordBearer
from pydantic_settings import BaseSettings, SettingsConfigDict

oauth2_scheme = OAuth2PasswordBearer(tokenUrl="/auth/login")


class Settings(BaseSettings):
    app_name: str = "godemo"
    jwt_secret: str = "dev-secret-change-me-to-at-least-48-bytes-for-hs384-compatibility"
    jwt_algorithm: str = "HS256"
    access_token_expire_minutes: int = 30

    model_config = SettingsConfigDict(env_prefix="godemo_")


def create_token(user_id: int, settings: Settings) -> str:
    now = datetime.now(UTC)
    payload = {
        "sub": str(user_id),
        "iat": now,
        "exp": now + timedelta(minutes=settings.access_token_expire_minutes),
    }
    return jwt.encode(payload, settings.jwt_secret, algorithm=settings.jwt_algorithm)


def create_app(settings: Settings | None = None) -> FastAPI:
    cfg = settings or Settings()
    app = FastAPI(title=cfg.app_name)

    def current_user(token: Annotated[str, Depends(oauth2_scheme)]) -> int:
        try:
            payload = jwt.decode(token, cfg.jwt_secret, algorithms=[cfg.jwt_algorithm])
            return int(payload["sub"])
        except (jwt.PyJWTError, KeyError, ValueError) as exc:
            raise HTTPException(
                status_code=status.HTTP_401_UNAUTHORIZED,
                detail="invalid token",
                headers={"WWW-Authenticate": "Bearer"},
            ) from exc

    @app.get("/me")
    def me(user_id: Annotated[int, Depends(current_user)]) -> dict[str, int]:
        return {"user_id": user_id}

    return app


app = create_app()

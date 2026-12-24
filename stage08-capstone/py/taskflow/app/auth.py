"""bcrypt 密码哈希与 JWT（HS256）。"""

from datetime import UTC, datetime, timedelta

import bcrypt
import jwt

from taskflow.app.errors import unauthorized


def hash_password(password: str) -> str:
    return bcrypt.hashpw(password.encode(), bcrypt.gensalt(rounds=4)).decode()


def check_password(hash_: str, password: str) -> bool:
    return bcrypt.checkpw(password.encode(), hash_.encode())


def create_token(secret: str, user_id: int, ttl_hours: int) -> str:
    now = datetime.now(UTC)
    payload = {"uid": user_id, "iat": now, "exp": now + timedelta(hours=ttl_hours)}
    return jwt.encode(payload, secret, algorithm="HS256")


def parse_token(secret: str, raw: str) -> int:
    try:
        payload = jwt.decode(raw, secret, algorithms=["HS256"])
        return int(payload["uid"])
    except (jwt.PyJWTError, KeyError, ValueError, TypeError) as exc:
        raise unauthorized() from exc

"""redis-py 缓存（cache-aside）与分布式锁，对照 Go 版 ex05。"""

import json
import random
import threading
import uuid
from collections.abc import Callable

import redis

RELEASE_LOCK_SCRIPT = """
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
end
return 0
"""


class UserCache:
    def __init__(self, client: redis.Redis, load: Callable[[int], dict[str, object]]) -> None:
        self.client = client
        self.load = load
        self._lock = threading.Lock()

    def get(self, user_id: int) -> dict[str, object]:
        key = f"user:{user_id}"
        raw = self.client.get(key)
        if raw is not None:
            return json.loads(raw)
        # 简化版的 singleflight：同一进程内串行重建热点 key
        with self._lock:
            raw = self.client.get(key)
            if raw is not None:
                return json.loads(raw)
            user = self.load(user_id)
            ttl = 300 + random.randint(0, 150)
            self.client.setex(key, ttl, json.dumps(user))
            return user

    def try_lock(self, name: str, ttl: int = 10) -> str | None:
        owner = uuid.uuid4().hex
        if self.client.set(f"lock:{name}", owner, nx=True, ex=ttl):
            return owner
        return None

    def unlock(self, name: str, owner: str) -> bool:
        return bool(self.client.eval(RELEASE_LOCK_SCRIPT, 1, f"lock:{name}", owner))

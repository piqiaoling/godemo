import fakeredis

from s06_redis import UserCache


def test_cache_and_lock():
    r = fakeredis.FakeRedis()
    calls = 0

    def load(user_id: int) -> dict[str, object]:
        nonlocal calls
        calls += 1
        return {"id": user_id, "name": "Alice"}

    cache = UserCache(r, load)
    for _ in range(5):
        assert cache.get(1) == {"id": 1, "name": "Alice"}
    assert calls == 1
    assert r.ttl("user:1") >= 300

    owner = cache.try_lock("task")
    assert owner is not None
    assert cache.try_lock("task") is None
    assert cache.unlock("task", "wrong-owner") is False
    assert r.exists("lock:task") == 1
    assert cache.unlock("task", owner) is True
    assert r.exists("lock:task") == 0

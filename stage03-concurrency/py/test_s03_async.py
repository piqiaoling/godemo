import asyncio

import httpx2
import pytest

from s03_async import app, blocking_sleeps, fetch_all, nonblocking_sleeps


@pytest.mark.asyncio
async def test_fetch_all_via_asgi_transport(monkeypatch: pytest.MonkeyPatch):
    transport = httpx2.ASGITransport(app=app)
    original = httpx2.AsyncClient

    def make_client(**kwargs):
        return original(transport=transport, base_url="http://test", **kwargs)

    monkeypatch.setattr(httpx2, "AsyncClient", make_client)
    statuses = await fetch_all(["/a", "/b", "/c"], timeout=1.0)
    assert statuses == [200, 200, 200]


@pytest.mark.asyncio
async def test_blocking_vs_nonblocking():
    blocking = await asyncio.wait_for(blocking_sleeps(), timeout=2)
    nonblocking = await asyncio.wait_for(nonblocking_sleeps(), timeout=2)
    assert blocking > 0.15
    assert nonblocking < blocking

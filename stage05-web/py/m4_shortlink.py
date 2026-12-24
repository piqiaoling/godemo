"""M4 短链接服务（Python/FastAPI 版），接口与 Go 版一致。"""

import threading
import uuid
from urllib.parse import urlparse

from fastapi import FastAPI, HTTPException
from fastapi.responses import RedirectResponse
from pydantic import BaseModel


class LinkCreate(BaseModel):
    url: str


class Link(BaseModel):
    code: str
    url: str
    clicks: int = 0


class Store:
    def __init__(self) -> None:
        self._lock = threading.RLock()
        self._links: dict[str, Link] = {}

    def create(self, raw_url: str) -> Link:
        parsed = urlparse(raw_url)
        if parsed.scheme not in {"http", "https"} or not parsed.netloc:
            raise ValueError("invalid url")
        with self._lock:
            code = uuid.uuid4().hex[:8]
            while code in self._links:
                code = uuid.uuid4().hex[:8]
            link = Link(code=code, url=raw_url)
            self._links[code] = link
            return link

    def resolve(self, code: str) -> str | None:
        with self._lock:
            link = self._links.get(code)
            if link is None:
                return None
            link.clicks += 1
            return link.url

    def stats(self, code: str) -> Link | None:
        with self._lock:
            link = self._links.get(code)
            return link.model_copy() if link else None


def create_app() -> FastAPI:
    app = FastAPI(title="Shortlink")
    store = Store()

    @app.post("/links", response_model=Link, status_code=201)
    def create_link(body: LinkCreate) -> Link:
        try:
            return store.create(body.url)
        except ValueError as exc:
            raise HTTPException(status_code=400, detail=str(exc)) from exc

    @app.get("/links/{code}/stats", response_model=Link)
    def stats(code: str) -> Link:
        link = store.stats(code)
        if link is None:
            raise HTTPException(status_code=404, detail="not found")
        return link

    @app.get("/{code}")
    def redirect(code: str) -> RedirectResponse:
        target = store.resolve(code)
        if target is None:
            raise HTTPException(status_code=404, detail="not found")
        return RedirectResponse(url=target, status_code=302)

    return app


app = create_app()

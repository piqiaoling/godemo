"""TaskFlow FastAPI 应用入口：组装依赖、中间件、路由与生命周期。"""

import json
import logging
import threading
import time
import uuid
from collections import deque
from collections.abc import AsyncIterator, Awaitable, Callable
from contextlib import asynccontextmanager

from fastapi import FastAPI, Request
from fastapi.responses import PlainTextResponse, Response
from prometheus_client import CONTENT_TYPE_LATEST, Counter, Histogram, generate_latest
from sqlalchemy import create_engine
from sqlalchemy.orm import sessionmaker
from sqlalchemy.pool import StaticPool

from taskflow.app.config import Settings
from taskflow.app.errors import install_error_handlers
from taskflow.app.events import EventBus
from taskflow.app.models import Base
from taskflow.app.routers import auth, stats, tasks
from taskflow.app.service import TaskService
from taskflow.app.workers.notifications import create_notification

REQUESTS = Counter("taskflow_http_requests_total", "HTTP 请求总数", ["method", "route", "status"])
DURATION = Histogram("taskflow_http_request_duration_seconds", "HTTP 请求耗时", ["method", "route"])


class LoginLimiter:
    """滑动窗口登录限流，与 Go 版每秒 N 次的行为对齐。"""

    def __init__(self, per_second: int) -> None:
        self._per_second = per_second
        self._hits: deque[float] = deque()
        self._lock = threading.Lock()

    def allow(self) -> bool:
        now = time.monotonic()
        with self._lock:
            while self._hits and now - self._hits[0] >= 1.0:
                self._hits.popleft()
            if len(self._hits) >= self._per_second:
                return False
            self._hits.append(now)
            return True


def create_app(db_url: str | None = None, cfg: Settings | None = None) -> FastAPI:
    cfg = cfg or Settings()
    url = db_url or cfg.db_url
    if url == "sqlite://":
        engine = create_engine(url, connect_args={"check_same_thread": False}, poolclass=StaticPool)
    else:
        engine = create_engine(
            url, connect_args={"check_same_thread": False} if url.startswith("sqlite") else {}
        )
    Base.metadata.create_all(engine)
    factory = sessionmaker(bind=engine, expire_on_commit=False)

    @asynccontextmanager
    async def lifespan(app: FastAPI) -> AsyncIterator[None]:
        yield
        bus.close()
        engine.dispose()

    app = FastAPI(title=cfg.app_name, lifespan=lifespan)
    bus = EventBus(factory, create_notification)
    app.state.service = TaskService(factory, bus, cfg)
    app.state.login_limiter = LoginLimiter(cfg.login_rate_per_second)
    app.state.bus = bus

    install_error_handlers(app)

    @app.middleware("http")
    async def observe(
        request: Request, call_next: Callable[[Request], Awaitable[Response]]
    ) -> Response:
        request_id = request.headers.get("X-Request-ID", uuid.uuid4().hex[:16])
        start = time.perf_counter()
        response = await call_next(request)
        route = getattr(request.scope.get("route"), "path", "unmatched")
        REQUESTS.labels(request.method, route, str(response.status_code)).inc()
        DURATION.labels(request.method, route).observe(time.perf_counter() - start)
        response.headers["X-Request-ID"] = request_id
        logging.info(
            json.dumps(
                {
                    "request_id": request_id,
                    "method": request.method,
                    "path": request.url.path,
                    "status": response.status_code,
                    "duration_ms": round((time.perf_counter() - start) * 1000, 2),
                },
                ensure_ascii=False,
            )
        )
        return response

    @app.get("/healthz")
    def healthz() -> PlainTextResponse:
        return PlainTextResponse("ok")

    @app.get("/readyz")
    def readyz() -> PlainTextResponse:
        return PlainTextResponse("ready")

    @app.get("/metrics")
    def metrics() -> Response:
        return Response(generate_latest(), media_type=CONTENT_TYPE_LATEST)

    app.include_router(auth.router)
    app.include_router(tasks.router)
    app.include_router(stats.router)
    return app


app = create_app()

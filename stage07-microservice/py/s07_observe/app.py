"""FastAPI 可观测性：JSON 日志、request id、Prometheus RED 指标、健康检查。"""

import logging
import time
import uuid

from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse, Response
from prometheus_client import CONTENT_TYPE_LATEST, Counter, Histogram, generate_latest

REQUESTS = Counter("http_requests_total", "HTTP 请求总数", ["method", "route", "status"])
DURATION = Histogram("http_request_duration_seconds", "HTTP 请求耗时", ["method", "route"])


def create_app() -> FastAPI:
    app = FastAPI(title="Observable API")

    @app.middleware("http")
    async def observe(request: Request, call_next):
        request_id = request.headers.get("X-Request-ID", uuid.uuid4().hex[:16])
        start = time.perf_counter()
        response = await call_next(request)
        # 用路由模板作为标签，避免 URL 中的动态 id 造成高基数
        route = request.scope.get("route")
        route_name = getattr(route, "path", "unmatched")
        REQUESTS.labels(request.method, route_name, str(response.status_code)).inc()
        DURATION.labels(request.method, route_name).observe(time.perf_counter() - start)
        response.headers["X-Request-ID"] = request_id
        logging.info(
            "request",
            extra={"request_id": request_id, "method": request.method, "path": request.url.path},
        )
        return response

    @app.get("/healthz")
    def healthz() -> JSONResponse:
        return JSONResponse({"status": "ok"})

    @app.get("/readyz")
    def readyz() -> JSONResponse:
        return JSONResponse({"status": "ready"})

    @app.get("/metrics")
    def metrics() -> Response:
        return Response(generate_latest(), media_type=CONTENT_TYPE_LATEST)

    @app.get("/todos/{item_id}")
    def get_todo(item_id: int) -> dict[str, object]:
        return {"id": item_id, "title": "demo"}

    return app


app = create_app()

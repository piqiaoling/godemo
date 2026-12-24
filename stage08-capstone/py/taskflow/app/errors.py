"""统一错误码与异常处理。"""

from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse
from starlette.exceptions import HTTPException as StarletteHTTPException


class AppError(Exception):
    def __init__(self, status_code: int, code: str, message: str) -> None:
        super().__init__(message)
        self.status_code = status_code
        self.code = code
        self.message = message


def bad_request(msg: str) -> AppError:
    return AppError(400, "BAD_REQUEST", msg)


def unauthorized() -> AppError:
    return AppError(401, "UNAUTHORIZED", "未登录或令牌无效")


def not_found() -> AppError:
    return AppError(404, "NOT_FOUND", "资源不存在")


def conflict() -> AppError:
    return AppError(409, "CONFLICT", "资源已存在")


def rate_limited() -> AppError:
    return AppError(429, "RATE_LIMITED", "请求过于频繁")


def install_error_handlers(app: FastAPI) -> None:
    @app.exception_handler(AppError)
    async def app_error_handler(request: Request, exc: AppError) -> JSONResponse:
        return JSONResponse(
            status_code=exc.status_code,
            content={"code": exc.code, "message": exc.message},
        )

    @app.exception_handler(RequestValidationError)
    async def validation_handler(request: Request, exc: RequestValidationError) -> JSONResponse:
        return JSONResponse(status_code=400, content={"code": "BAD_REQUEST", "message": "参数错误"})

    @app.exception_handler(StarletteHTTPException)
    async def http_handler(request: Request, exc: StarletteHTTPException) -> JSONResponse:
        return JSONResponse(
            status_code=exc.status_code,
            content={"code": "ERROR", "message": str(exc.detail)},
        )

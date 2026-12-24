"""注册、登录、当前用户。"""

from fastapi import APIRouter, Request

from taskflow.app.deps import CurrentUser, ServiceDep
from taskflow.app.errors import rate_limited
from taskflow.app.schemas import LoginOut, LoginReq, RegisterReq, UserOut

router = APIRouter(prefix="/api/v1", tags=["auth"])


def check_login_rate(request: Request) -> None:
    limiter = request.app.state.login_limiter
    if not limiter.allow():
        raise rate_limited()


@router.post("/auth/register", response_model=UserOut, status_code=201)
def register(body: RegisterReq, service: ServiceDep, request: Request) -> UserOut:
    check_login_rate(request)
    return service.register(body)


@router.post("/auth/login", response_model=LoginOut)
def login(body: LoginReq, service: ServiceDep, request: Request) -> LoginOut:
    check_login_rate(request)
    return service.login(body)


@router.get("/me", response_model=UserOut)
def me(user: CurrentUser) -> UserOut:
    return user

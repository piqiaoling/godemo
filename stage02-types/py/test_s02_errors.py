import pytest

from s02_errors import (
    ApiError,
    NotFoundError,
    UserRepository,
    UserService,
    ValidationAppError,
    handle,
)


def test_chained_exception():
    svc = UserService(UserRepository())
    with pytest.raises(NotFoundError) as exc_info:
        svc.describe(99)
    assert isinstance(exc_info.value.__cause__, NotFoundError)


def test_handle_translates_errors():
    svc = UserService(UserRepository())
    assert handle(svc, 1) == "user: Alice"
    assert handle(svc, 99) == ApiError(404, "NOT_FOUND", "查询用户失败: 用户 99 不存在")
    assert handle(svc, -1) == ApiError(400, "BAD_REQUEST", "用户 ID 必须为正数")
    with pytest.raises(ValidationAppError):
        svc.describe(0)

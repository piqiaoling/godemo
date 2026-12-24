"""自定义异常层次：服务层抛出领域异常，接口层捕获并转换为 API 错误。"""

from dataclasses import dataclass


class AppError(Exception):
    code = "INTERNAL_ERROR"


class NotFoundError(AppError):
    code = "NOT_FOUND"


class ValidationAppError(AppError):
    code = "BAD_REQUEST"


@dataclass(frozen=True)
class ApiError:
    status: int
    code: str
    message: str


class UserRepository:
    def __init__(self) -> None:
        self._users: dict[int, str] = {1: "Alice"}

    def get(self, user_id: int) -> str:
        if user_id not in self._users:
            raise NotFoundError(f"用户 {user_id} 不存在")
        return self._users[user_id]


class UserService:
    def __init__(self, repo: UserRepository) -> None:
        self.repo = repo

    def describe(self, user_id: int) -> str:
        if user_id <= 0:
            raise ValidationAppError("用户 ID 必须为正数")
        try:
            name = self.repo.get(user_id)
        except NotFoundError as exc:
            raise NotFoundError(f"查询用户失败: {exc}") from exc
        return f"user: {name}"


def handle(service: UserService, user_id: int) -> ApiError | str:
    try:
        return service.describe(user_id)
    except AppError as exc:
        status = 404 if isinstance(exc, NotFoundError) else 400
        return ApiError(status=status, code=exc.code, message=str(exc))


if __name__ == "__main__":
    svc = UserService(UserRepository())
    print(handle(svc, 1))
    print(handle(svc, 99))

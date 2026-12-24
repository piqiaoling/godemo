"""统计接口（结果缓存到内存，写操作后主动失效）。"""

from fastapi import APIRouter

from taskflow.app.deps import CurrentUser, ServiceDep
from taskflow.app.schemas import StatsOut

router = APIRouter(prefix="/api/v1", tags=["stats"])


@router.get("/stats", response_model=StatsOut)
def stats(service: ServiceDep, user: CurrentUser) -> StatsOut:
    return service.stats(user.id)

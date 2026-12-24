"""内存 SQLite 测试：用 StaticPool 保证多线程/多连接共享同一数据库。"""

import pytest
from sqlalchemy import create_engine
from sqlalchemy.orm import Session
from sqlalchemy.pool import StaticPool

from s06_db.models import Base
from s06_db.repository import TodoRepository


@pytest.fixture
def repo():
    engine = create_engine(
        "sqlite://",
        connect_args={"check_same_thread": False},
        poolclass=StaticPool,
    )
    Base.metadata.create_all(engine)
    with Session(engine) as session:
        yield TodoRepository(session)
    engine.dispose()


def test_repository_crud(repo: TodoRepository):
    assert repo.list() == []
    todo = repo.add("写仓储")
    assert todo.id == 1
    assert repo.get(todo.id) is todo
    assert repo.set_done(todo.id, True) is not None
    assert repo.get(todo.id).done is True
    assert repo.set_done(9999, True) is None
    assert len(repo.list()) == 1
    assert repo.delete(todo.id) is True
    assert repo.delete(todo.id) is False

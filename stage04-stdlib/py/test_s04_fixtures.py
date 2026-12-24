import os

import pytest

from s04_fixtures import Resource, read_greeting


@pytest.fixture(scope="module")
def shared_resource() -> Resource:
    res = Resource("module")
    res.open()
    yield res
    res.close()


@pytest.fixture
def dependent_resource(shared_resource: Resource) -> Resource:
    res = Resource("function")
    res.open()
    yield res
    res.close()


def test_module_scope(shared_resource: Resource):
    assert shared_resource.opened is True
    assert shared_resource.name == "module"


def test_dependency_and_yield_cleanup(dependent_resource: Resource):
    assert dependent_resource.opened is True
    dependent_resource.log.append("use")
    assert dependent_resource.log == ["open", "use"]


def test_monkeypatch(monkeypatch: pytest.MonkeyPatch):
    monkeypatch.setenv("BASE_URL", "http://local")
    assert read_greeting(os.environ["BASE_URL"]) == "http://local/hello"


def test_tmp_path(tmp_path):
    p = tmp_path / "sample.txt"
    p.write_text("hello", encoding="utf-8")
    assert p.read_text(encoding="utf-8") == "hello"

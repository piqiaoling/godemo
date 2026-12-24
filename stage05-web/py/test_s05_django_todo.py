import os

import pytest

os.environ.setdefault("DJANGO_SETTINGS_MODULE", "s05_django_todo.settings")

import django  # noqa: E402

django.setup()

from django.core.management import call_command  # noqa: E402
from django.test import Client  # noqa: E402


@pytest.fixture(scope="module", autouse=True)
def migrate_db():
    call_command("migrate", verbosity=0)


def test_drf_todo_api():
    client = Client()
    assert client.get("/api/v1/todos").json() == []
    bad = client.post("/api/v1/todos", data={"title": ""}, content_type="application/json")
    assert bad.status_code == 400
    resp = client.post("/api/v1/todos", data={"title": "Django"}, content_type="application/json")
    assert resp.status_code == 201
    item = resp.json()
    assert item["id"] == 1
    assert client.get("/api/v1/todos/1").json() == item
    assert client.get("/api/v1/todos/99").status_code == 404
    assert client.delete("/api/v1/todos/1").status_code == 204
    assert client.delete("/api/v1/todos/1").status_code == 404

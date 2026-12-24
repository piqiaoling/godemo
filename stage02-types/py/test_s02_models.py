import pytest
from pydantic import ValidationError

from s02_models import User, parse_user


def test_valid_user():
    user = parse_user({"name": "Alice", "email": "Alice@Example.COM", "age": 20})
    assert user.email == "alice@example.com"
    assert user.age == 20
    assert user.active is False


def test_invalid_input_raises_validation_error():
    with pytest.raises(ValidationError):
        parse_user({"name": "", "email": "bad"})
    with pytest.raises(ValidationError):
        parse_user({"name": "Alice", "email": "a@b.com", "age": 200})


def test_json_schema():
    schema = User.model_json_schema()
    assert "name" in schema["properties"]
    assert "age" in schema["properties"]

from s09_typing.demo import EnglishGreeter, UserDict, decorate_with_log, double


def test_typing_features():
    greeter: EnglishGreeter = EnglishGreeter()
    assert greeter.greet("Go") == "Hello, Go"

    user: UserDict = {"id": 1, "name": "Alice"}
    assert user["name"] == "Alice"

    @decorate_with_log
    def greet(name: str) -> str:
        return f"hi {name}"

    assert greet("Bob") == "[log] hi Bob"
    assert double(3) == 6
    assert double("ab") == "abab"

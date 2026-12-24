from s03_threads import run


def test_producer_consumer():
    assert run(20, 3) == [i * i for i in range(1, 21)]

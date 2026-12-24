from s09_profile.profile_demo import measure, numpy_dot, profile_slow_dot, slow_dot


def test_numpy_matches_loop():
    a = [1.0, 2.0, 3.0]
    b = [4.0, 5.0, 6.0]
    assert slow_dot(a, b) == numpy_dot(a, b) == 32.0


def test_profile_and_speedup():
    assert "slow_dot" in profile_slow_dot(1000)
    timings = measure(20_000)
    assert timings["numpy"] < timings["python_loop"]

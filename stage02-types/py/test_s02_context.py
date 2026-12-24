import os
from pathlib import Path

import pytest

from s02_context import chdir, timer


def test_timer_records_elapsed():
    with timer() as elapsed:
        sum(range(100))
    assert elapsed[0] >= 0


def test_chdir_restores_on_normal_exit(tmp_path: Path):
    before = os.getcwd()
    with chdir(tmp_path):
        assert Path.cwd() == tmp_path
    assert os.getcwd() == before


def test_chdir_restores_on_exception(tmp_path: Path):
    before = os.getcwd()
    with pytest.raises(RuntimeError), chdir(tmp_path):
        assert Path.cwd() == tmp_path
        raise RuntimeError("boom")
    assert os.getcwd() == before

"""让 pytest 找到 `stage08-capstone/py` 下的 taskflow 包。"""

import sys
from pathlib import Path

_py_root = str(Path(__file__).resolve().parents[2])
if _py_root not in sys.path:
    sys.path.insert(0, _py_root)

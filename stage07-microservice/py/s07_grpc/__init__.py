"""protoc 生成的 todo_pb2_grpc.py 使用绝对导入 `from todo.v1 import ...`，
把本目录加入 sys.path 以便直接导入 s07_grpc.todo.v1。"""

import sys
from pathlib import Path

_gen_dir = str(Path(__file__).resolve().parent)
if _gen_dir not in sys.path:
    sys.path.insert(0, _gen_dir)

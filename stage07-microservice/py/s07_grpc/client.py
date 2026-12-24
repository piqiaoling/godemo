"""Python gRPC 客户端，演示与 Go 版互通。"""

import grpc

from s07_grpc.server import TOKEN
from s07_grpc.todo.v1 import todo_pb2, todo_pb2_grpc


def call_demo(port: int = 50052) -> None:
    with grpc.insecure_channel(f"127.0.0.1:{port}") as channel:
        stub = todo_pb2_grpc.TodoServiceStub(channel)
        md = (("authorization", TOKEN),)
        created = stub.CreateTodo(todo_pb2.CreateTodoRequest(title="via python"), metadata=md)
        print("created:", created)
        for item in stub.ListTodos(todo_pb2.ListTodosRequest(), metadata=md):
            print("stream:", item)


if __name__ == "__main__":
    call_demo()

import grpc
import pytest

from s07_grpc.server import TOKEN, serve
from s07_grpc.todo.v1 import todo_pb2, todo_pb2_grpc


@pytest.fixture
def grpc_port():
    server, port = serve(0)
    yield port
    server.stop(grace=0)


def test_grpc_todo(grpc_port: int):
    with grpc.insecure_channel(f"127.0.0.1:{grpc_port}") as channel:
        stub = todo_pb2_grpc.TodoServiceStub(channel)
        md = (("authorization", TOKEN),)
        with pytest.raises(grpc.RpcError) as exc:
            stub.GetTodo(todo_pb2.GetTodoRequest(id=1))
        assert exc.value.code() == grpc.StatusCode.UNAUTHENTICATED

        created = stub.CreateTodo(todo_pb2.CreateTodoRequest(title="grpc"), metadata=md)
        assert created.id == 1
        assert stub.GetTodo(todo_pb2.GetTodoRequest(id=1), metadata=md).title == "grpc"
        with pytest.raises(grpc.RpcError) as exc:
            stub.GetTodo(todo_pb2.GetTodoRequest(id=99), metadata=md)
        assert exc.value.code() == grpc.StatusCode.NOT_FOUND
        assert list(stub.ListTodos(todo_pb2.ListTodosRequest(), metadata=md)) == [created]

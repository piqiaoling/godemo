"""Python 版 Todo gRPC 服务，实现与 Go 版相同的 proto 契约。"""

from concurrent import futures
from threading import Lock

import grpc

from s07_grpc.todo.v1 import todo_pb2, todo_pb2_grpc

TOKEN = "Bearer demo-token"


class AuthInterceptor(grpc.ServerInterceptor):
    def intercept_service(self, continuation, handler_call_details):
        md = dict(handler_call_details.invocation_metadata or ())
        if md.get("authorization") == TOKEN:
            return continuation(handler_call_details)

        def deny(request, context):
            context.abort(grpc.StatusCode.UNAUTHENTICATED, "missing or invalid token")

        def deny_stream(request, context):
            context.abort(grpc.StatusCode.UNAUTHENTICATED, "missing or invalid token")
            yield  # pragma: no cover

        original = continuation(handler_call_details)
        if original is not None and original.response_streaming:
            return grpc.unary_stream_rpc_method_handler(deny_stream)
        return grpc.unary_unary_rpc_method_handler(deny)


class TodoServicer(todo_pb2_grpc.TodoServiceServicer):
    def __init__(self) -> None:
        self._lock = Lock()
        self._next_id = 0
        self._items: dict[int, todo_pb2.Todo] = {}

    def CreateTodo(self, request, context):
        if not request.title.strip():
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, "title is required")
        with self._lock:
            self._next_id += 1
            todo = todo_pb2.Todo(id=self._next_id, title=request.title)
            self._items[todo.id] = todo
            return todo

    def GetTodo(self, request, context):
        with self._lock:
            todo = self._items.get(request.id)
        if todo is None:
            context.abort(grpc.StatusCode.NOT_FOUND, f"todo {request.id} not found")
        return todo

    def ListTodos(self, request, context):
        with self._lock:
            items = list(self._items.values())
        yield from items


def serve(port: int = 50052):
    server = grpc.server(
        futures.ThreadPoolExecutor(max_workers=8), interceptors=[AuthInterceptor()]
    )
    todo_pb2_grpc.add_TodoServiceServicer_to_server(TodoServicer(), server)
    bound = server.add_insecure_port(f"127.0.0.1:{port}")
    server.start()
    return server, bound


if __name__ == "__main__":
    srv, bound_port = serve()
    print("grpc listening on", bound_port)
    srv.wait_for_termination()

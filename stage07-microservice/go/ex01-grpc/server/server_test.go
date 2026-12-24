package main

import (
	"context"
	"io"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"godemo/stage07-microservice/go/ex01-grpc/gen/todov1"
)

func startTestServer(t *testing.T) todov1.TodoServiceClient {
	t.Helper()
	lis := bufconn.Listen(1024 * 1024)
	srv := newGRPCServer()
	todov1.RegisterTodoServiceServer(srv, newTodoServer())
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, s string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return todov1.NewTodoServiceClient(conn)
}

func authed(ctx context.Context) context.Context {
	return metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", "Bearer demo-token"))
}

func TestGRPCTodoService(t *testing.T) {
	client := startTestServer(t)
	ctx, cancel := context.WithTimeout(authed(context.Background()), 3*time.Second)
	defer cancel()

	if _, err := client.CreateTodo(ctx, &todov1.CreateTodoRequest{Title: ""}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("空标题期望 InvalidArgument, 得到 %v", err)
	}
	created, err := client.CreateTodo(ctx, &todov1.CreateTodoRequest{Title: "gRPC"})
	if err != nil || created.GetId() != 1 {
		t.Fatalf("CreateTodo = %+v, %v", created, err)
	}
	got, err := client.GetTodo(ctx, &todov1.GetTodoRequest{Id: 1})
	if err != nil || got.GetTitle() != "gRPC" {
		t.Fatalf("GetTodo = %+v, %v", got, err)
	}
	if _, err := client.GetTodo(ctx, &todov1.GetTodoRequest{Id: 99}); status.Code(err) != codes.NotFound {
		t.Fatalf("不存在期望 NotFound, 得到 %v", err)
	}

	stream, err := client.ListTodos(ctx, &todov1.ListTodosRequest{})
	if err != nil {
		t.Fatal(err)
	}
	var count int
	for {
		_, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		count++
	}
	if count != 1 {
		t.Fatalf("服务端流期望 1 条, 得到 %d", count)
	}

	// 无认证上下文必须被拦截器拒绝
	if _, err := client.GetTodo(context.Background(), &todov1.GetTodoRequest{Id: 1}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("无 token 期望 Unauthenticated, 得到 %v", err)
	}
}

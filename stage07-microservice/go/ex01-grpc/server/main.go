package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"godemo/stage07-microservice/go/ex01-grpc/gen/todov1"
)

type todoServer struct {
	todov1.UnimplementedTodoServiceServer
	mu     sync.RWMutex
	nextID int64
	items  map[int64]*todov1.Todo
}

func newTodoServer() *todoServer {
	return &todoServer{items: make(map[int64]*todov1.Todo)}
}

func (s *todoServer) CreateTodo(ctx context.Context, req *todov1.CreateTodoRequest) (*todov1.Todo, error) {
	if strings.TrimSpace(req.GetTitle()) == "" {
		return nil, status.Error(codes.InvalidArgument, "title is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	todo := &todov1.Todo{Id: s.nextID, Title: req.GetTitle()}
	s.items[todo.GetId()] = todo
	return todo, nil
}

func (s *todoServer) GetTodo(ctx context.Context, req *todov1.GetTodoRequest) (*todov1.Todo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	todo, ok := s.items[req.GetId()]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "todo %d not found", req.GetId())
	}
	return todo, nil
}

func (s *todoServer) ListTodos(req *todov1.ListTodosRequest, stream grpc.ServerStreamingServer[todov1.Todo]) error {
	s.mu.RLock()
	items := make([]*todov1.Todo, 0, len(s.items))
	for _, t := range s.items {
		items = append(items, t)
	}
	s.mu.RUnlock()
	for _, t := range items {
		if err := stream.Send(t); err != nil {
			return err
		}
	}
	return nil
}

func authUnaryInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok || len(md.Get("authorization")) == 0 || md.Get("authorization")[0] != "Bearer demo-token" {
		return nil, status.Error(codes.Unauthenticated, "missing or invalid token")
	}
	return handler(ctx, req)
}

func authStreamInterceptor(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	md, ok := metadata.FromIncomingContext(ss.Context())
	if !ok || len(md.Get("authorization")) == 0 || md.Get("authorization")[0] != "Bearer demo-token" {
		return status.Error(codes.Unauthenticated, "missing or invalid token")
	}
	return handler(srv, ss)
}

func loggingUnaryInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	slog.Info("unary", "method", info.FullMethod)
	return handler(ctx, req)
}

func newGRPCServer() *grpc.Server {
	return grpc.NewServer(
		grpc.ChainUnaryInterceptor(loggingUnaryInterceptor, authUnaryInterceptor),
		grpc.StreamInterceptor(authStreamInterceptor),
	)
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		panic(err)
	}
	srv := newGRPCServer()
	todov1.RegisterTodoServiceServer(srv, newTodoServer())
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		srv.GracefulStop()
	}()
	slog.Info("grpc listening", "addr", lis.Addr())
	if err := srv.Serve(lis); err != nil {
		panic(err)
	}
}

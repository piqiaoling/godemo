package main

import (
	"context"
	"io"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	"godemo/stage07-microservice/go/ex01-grpc/gen/todov1"
)

func main() {
	conn, err := grpc.NewClient("127.0.0.1:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	client := todov1.NewTodoServiceClient(conn)
	ctx, cancel := context.WithTimeout(
		metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer demo-token")),
		3*time.Second,
	)
	defer cancel()

	created, err := client.CreateTodo(ctx, &todov1.CreateTodoRequest{Title: "via client"})
	if err != nil {
		log.Fatal(err)
	}
	log.Println("created:", created)

	stream, err := client.ListTodos(ctx, &todov1.ListTodosRequest{})
	if err != nil {
		log.Fatal(err)
	}
	for {
		item, err := stream.Recv()
		if err == io.EOF {
			return
		}
		if err != nil {
			log.Fatal(err)
		}
		log.Println("stream item:", item)
	}
}

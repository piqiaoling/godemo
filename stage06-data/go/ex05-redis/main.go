package main

import (
	"context"
	"fmt"
	"os"

	"github.com/redis/go-redis/v9"
)

func main() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:6379"
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	defer rdb.Close()
	store := NewUserStore(rdb, func(ctx context.Context, id int) (User, error) {
		return User{ID: id, Name: "Alice"}, nil
	})
	u, err := store.Get(context.Background(), 1)
	fmt.Println(u, err)
}

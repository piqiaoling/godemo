package main

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestCacheAsideAndLock(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	var loads atomic.Int64
	store := NewUserStore(rdb, func(ctx context.Context, id int) (User, error) {
		loads.Add(1)
		return User{ID: id, Name: "Alice"}, nil
	})
	ctx := context.Background()
	for range 5 {
		u, err := store.Get(ctx, 1)
		if err != nil || u.Name != "Alice" {
			t.Fatalf("Get = %+v, %v", u, err)
		}
	}
	if loads.Load() != 1 {
		t.Fatalf("期望只回源一次，实际 %d 次", loads.Load())
	}

	// 分布式锁：持有者才能释放
	ok, err := store.TryLock(ctx, "task", "owner-A", time.Second)
	if err != nil || !ok {
		t.Fatalf("TryLock = %v, %v", ok, err)
	}
	ok, err = store.TryLock(ctx, "task", "owner-B", time.Second)
	if err != nil || ok {
		t.Fatalf("重复加锁应失败: %v, %v", ok, err)
	}
	if err := store.Unlock(ctx, "task", "owner-B"); err != nil {
		t.Fatal(err)
	}
	if got, _ := rdb.Exists(ctx, "lock:task").Result(); got != 1 {
		t.Fatal("owner-B 不应删掉 owner-A 的锁")
	}
	if err := store.Unlock(ctx, "task", "owner-A"); err != nil {
		t.Fatal(err)
	}
	if got, _ := rdb.Exists(ctx, "lock:task").Result(); got != 0 {
		t.Fatal("锁应已释放")
	}

	// 回源失败时传播错误
	failStore := NewUserStore(rdb, func(ctx context.Context, id int) (User, error) {
		return User{}, ErrNotFound
	})
	if _, err := failStore.Get(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("期望 ErrNotFound, 得到 %v", err)
	}
}

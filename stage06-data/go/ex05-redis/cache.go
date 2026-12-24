package main

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

var ErrNotFound = errors.New("user not found")

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type UserStore struct {
	rdb  *redis.Client
	sf   singleflight.Group
	load func(context.Context, int) (User, error) // 模拟数据库查询
}

func NewUserStore(rdb *redis.Client, load func(context.Context, int) (User, error)) *UserStore {
	return &UserStore{rdb: rdb, load: load}
}

func jitter(base time.Duration) time.Duration {
	// 过期时间加随机值，防止大量 key 同时过期造成雪崩
	return base + time.Duration(rand.Int63n(int64(base/2)))
}

// Get 使用 cache-aside + singleflight 防止热点 key 击穿。
func (s *UserStore) Get(ctx context.Context, id int) (User, error) {
	key := "user:" + strconv.Itoa(id)
	if raw, err := s.rdb.Get(ctx, key).Bytes(); err == nil {
		var u User
		if err := json.Unmarshal(raw, &u); err == nil {
			return u, nil
		}
	}
	v, err, _ := s.sf.Do(key, func() (any, error) {
		u, err := s.load(ctx, id)
		if err != nil {
			return nil, err
		}
		raw, err := json.Marshal(u)
		if err != nil {
			return nil, err
		}
		_ = s.rdb.Set(ctx, key, raw, jitter(5*time.Minute)).Err()
		return u, nil
	})
	if err != nil {
		return User{}, err
	}
	return v.(User), nil
}

// TryLock 用 SET NX PX 获取分布式锁；value 是唯一持有者标识。
func (s *UserStore) TryLock(ctx context.Context, key, owner string, ttl time.Duration) (bool, error) {
	return s.rdb.SetNX(ctx, "lock:"+key, owner, ttl).Result()
}

// Unlock 用 Lua 脚本原子地"比较持有者再删除"，避免误删他人锁。
func (s *UserStore) Unlock(ctx context.Context, key, owner string) error {
	const script = `
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
end
return 0`
	return s.rdb.Eval(ctx, script, []string{"lock:" + key}, owner).Err()
}

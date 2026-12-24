package main

import (
	"context"
	"net/http"
	"strconv"
	"strings"
)

type userIDKey struct{}

func Authenticate(secret string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}
		uid, err := ParseToken(secret, strings.TrimPrefix(h, "Bearer "))
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey{}, uid)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func UserID(ctx context.Context) (int, bool) {
	uid, ok := ctx.Value(userIDKey{}).(int)
	return uid, ok
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /me", func(w http.ResponseWriter, r *http.Request) {
		uid, _ := UserID(r.Context())
		_, _ = w.Write([]byte("user id: " + strconv.Itoa(uid)))
	})
	// 演示用：生产环境应从环境变量读取密钥
	_ = http.ListenAndServe(":8080", Authenticate("demo-secret", mux))
}

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestM5Service(t *testing.T) {
	t.Setenv("JWT_SECRET", "m5-secret")
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	r := newRouter(cfg)
	do := func(method, path, auth string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, nil)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		r.ServeHTTP(w, req)
		return w
	}
	if w := do(http.MethodGet, "/healthz", ""); w.Code != http.StatusOK {
		t.Fatalf("healthz: %d", w.Code)
	}
	if w := do(http.MethodGet, "/api/profile", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("无 token 应 401, 得到 %d", w.Code)
	}
	token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp": time.Now().Add(time.Minute).Unix(),
	}).SignedString([]byte(cfg.JWTSecret))
	if w := do(http.MethodGet, "/api/profile", "Bearer "+token); w.Code != http.StatusOK {
		t.Fatalf("合法 token 应 200, 得到 %d", w.Code)
	}
	metrics := do(http.MethodGet, "/metrics", "").Body.String()
	if !strings.Contains(metrics, `route="/api/profile"`) {
		t.Fatal("指标缺少路由模板")
	}
}

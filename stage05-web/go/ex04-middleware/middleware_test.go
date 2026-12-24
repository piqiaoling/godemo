package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRateLimitAndCORS(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORS(), RateLimit(10))
	r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	got429 := false
	for range 20 {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ping", nil))
		if w.Header().Get("Access-Control-Allow-Origin") != "*" {
			t.Fatal("缺少 CORS 响应头")
		}
		if w.Code == http.StatusTooManyRequests {
			got429 = true
			break
		}
		if w.Code != http.StatusOK {
			t.Fatalf("意外状态码 %d", w.Code)
		}
	}
	if !got429 {
		t.Fatal("连续请求应触发 429")
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodOptions, "/ping", nil))
	if w.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS 预检应返回 204，得到 %d", w.Code)
	}
}

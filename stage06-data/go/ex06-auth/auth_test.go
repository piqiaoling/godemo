package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestPasswordAndJWT(t *testing.T) {
	hash, err := HashPassword("secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckPassword(hash, "secret"); err != nil {
		t.Fatal(err)
	}
	if err := CheckPassword(hash, "wrong"); err == nil {
		t.Fatal("错误密码应失败")
	}

	token, err := IssueToken("my-secret", 42, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	uid, err := ParseToken("my-secret", token)
	if err != nil || uid != 42 {
		t.Fatalf("uid=%d, err=%v", uid, err)
	}
	if _, err := ParseToken("other-secret", token); err == nil {
		t.Fatal("错误密钥应失败")
	}

	// alg=none 必须被拒绝
	none := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{"uid": 42})
	raw, err := none.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseToken("my-secret", raw); err == nil {
		t.Fatal("alg=none 应被拒绝")
	}

	// 过期 token
	expired, err := IssueToken("my-secret", 42, -time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseToken("my-secret", expired); err == nil {
		t.Fatal("过期 token 应被拒绝")
	}
}

func TestAuthenticateMiddleware(t *testing.T) {
	h := Authenticate("my-secret", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid, ok := UserID(r.Context())
		if !ok || uid != 42 {
			t.Errorf("上下文中 uid = %d, %v", uid, ok)
		}
		w.WriteHeader(http.StatusOK)
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/me", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("无 token 应 401, 得到 %d", w.Code)
	}
	token, _ := IssueToken("my-secret", 42, time.Minute)
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("合法 token 应 200, 得到 %d", w.Code)
	}
	req = httptest.NewRequest(http.MethodGet, "/me", strings.NewReader(""))
	req.Header.Set("Authorization", "Bearer bad.token.value")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("非法 token 应 401, 得到 %d", w.Code)
	}
}

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestShortlink(t *testing.T) {
	r := newRouter()
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(`{"url":"ftp://bad"}`)))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("非法 URL 应返回 400, 得到 %d", w.Code)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(`{"url":"https://go.dev"}`)))
	if w.Code != http.StatusCreated {
		t.Fatalf("POST: %d %s", w.Code, w.Body.String())
	}
	var link Link
	if err := json.Unmarshal(w.Body.Bytes(), &link); err != nil || len(link.Code) != 8 {
		t.Fatalf("link = %+v, %v", link, err)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/"+link.Code, nil))
	if w.Code != http.StatusFound || w.Header().Get("Location") != "https://go.dev" {
		t.Fatalf("跳转异常: %d %s", w.Code, w.Header().Get("Location"))
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/links/"+link.Code+"/stats", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("stats: %d", w.Code)
	}
	var stats Link
	if err := json.Unmarshal(w.Body.Bytes(), &stats); err != nil || stats.Clicks != 1 {
		t.Fatalf("stats = %+v, %v", stats, err)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/zzzzzzzz", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("未知短码应返回 404, 得到 %d", w.Code)
	}
}

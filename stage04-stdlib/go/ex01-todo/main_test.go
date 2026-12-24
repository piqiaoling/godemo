package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTodoAPI(t *testing.T) {
	r := newRouter()

	// 列表为空 -> 200
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/todos", nil))
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("GET /todos: %d %s", w.Code, w.Body.String())
	}

	// 非法 JSON -> 400
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader("{bad")))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("POST bad json: %d", w.Code)
	}

	// 空标题 -> 400
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(`{"title":""}`)))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("POST empty title: %d", w.Code)
	}

	// 创建 -> 201
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(`{"title":"写 Go"}`)))
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /todos: %d %s", w.Code, w.Body.String())
	}
	var created Todo
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.ID != 1 || created.Title != "写 Go" {
		t.Fatalf("created = %+v, err = %v", created, err)
	}

	// 查询 -> 200
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/todos/1", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET /todos/1: %d", w.Code)
	}

	// 查询不存在 -> 404
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/todos/99", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("GET /todos/99: %d", w.Code)
	}

	// 非法 id -> 400
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/todos/abc", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("GET /todos/abc: %d", w.Code)
	}

	// 删除 -> 204，再删 -> 404
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/todos/1", nil))
	if w.Code != http.StatusNoContent {
		t.Fatalf("DELETE /todos/1: %d", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/todos/1", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("DELETE /todos/1 again: %d", w.Code)
	}
}

func TestRecoverMiddleware(t *testing.T) {
	h := recoverMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("期望 500，得到 %d", w.Code)
	}
}

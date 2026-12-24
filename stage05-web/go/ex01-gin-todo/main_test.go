package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGinTodoAPI(t *testing.T) {
	r := newRouter()
	do := func(method, path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		return w
	}

	if w := do(http.MethodGet, "/api/v1/todos", ""); w.Code != http.StatusOK {
		t.Fatalf("GET list: %d %s", w.Code, w.Body.String())
	}
	if w := do(http.MethodPost, "/api/v1/todos", `{"title":""}`); w.Code != http.StatusBadRequest {
		t.Fatalf("POST invalid: %d %s", w.Code, w.Body.String())
	}
	if w := do(http.MethodPost, "/api/v1/todos", `{bad`); w.Code != http.StatusBadRequest {
		t.Fatalf("POST bad json: %d", w.Code)
	}
	w := do(http.MethodPost, "/api/v1/todos", `{"title":"Gin Todo"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("POST: %d %s", w.Code, w.Body.String())
	}
	var created Todo
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.ID != 1 {
		t.Fatalf("created = %+v, %v", created, err)
	}
	if w.Header().Get("X-Request-ID") == "" {
		t.Fatal("缺少 X-Request-ID")
	}
	if w := do(http.MethodGet, "/api/v1/todos/1", ""); w.Code != http.StatusOK {
		t.Fatalf("GET one: %d", w.Code)
	}
	if w := do(http.MethodGet, "/api/v1/todos/99", ""); w.Code != http.StatusNotFound {
		t.Fatalf("GET missing: %d", w.Code)
	}
	if w := do(http.MethodDelete, "/api/v1/todos/1", ""); w.Code != http.StatusNoContent {
		t.Fatalf("DELETE: %d", w.Code)
	}
	if w := do(http.MethodDelete, "/api/v1/todos/1", ""); w.Code != http.StatusNotFound {
		t.Fatalf("DELETE again: %d", w.Code)
	}
}

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestChiRouter(t *testing.T) {
	r := newRouter()
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/todos", strings.NewReader(`{"title":"Chi"}`)))
	if w.Code != http.StatusCreated {
		t.Fatalf("POST: %d", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/todos/1", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET: %d", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/todos/99", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("GET missing: %d", w.Code)
	}
}

package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"godemo/stage04-stdlib/go/ex05-jsonapi/internal/repository"
	"godemo/stage04-stdlib/go/ex05-jsonapi/internal/service"
)

func TestHTTP(t *testing.T) {
	svc := service.NewTodoService(repository.NewMemoryRepo())
	r := New(svc).Router()

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(`{"title":"三层架构"}`)))
	if w.Code != http.StatusCreated {
		t.Fatalf("POST: %d", w.Code)
	}
	var todo service.Todo
	if err := json.Unmarshal(w.Body.Bytes(), &todo); err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/todos/"+strconv.Itoa(todo.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET: %d", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(`{"title":""}`)))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("POST invalid: %d", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/todos/999", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("GET missing: %d", w.Code)
	}
}

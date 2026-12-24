package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"godemo/stage04-stdlib/go/m3-bookmarks/internal/service"
)

func TestBookmarkHTTP(t *testing.T) {
	r := New(service.New()).Router()

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/bookmarks", strings.NewReader(`{"url":"https://go.dev","title":"Go"}`)))
	if w.Code != http.StatusCreated {
		t.Fatalf("POST: %d %s", w.Code, w.Body.String())
	}
	var created service.Bookmark
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.ID != 1 {
		t.Fatalf("created = %+v, %v", created, err)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/bookmarks?page=1&page_size=10", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET list: %d", w.Code)
	}
	var page service.Page
	if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil || page.Total != 1 {
		t.Fatalf("page = %+v, %v", page, err)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/bookmarks/1", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET one: %d", w.Code)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/bookmarks", strings.NewReader(`{"url":"","title":""}`)))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("POST invalid: %d", w.Code)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/bookmarks/99", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("GET missing: %d", w.Code)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/bookmarks/1", nil))
	if w.Code != http.StatusNoContent {
		t.Fatalf("DELETE: %d", w.Code)
	}
}

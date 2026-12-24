package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type Store struct {
	mu     sync.RWMutex
	nextID int
	items  map[int]Todo
}

func NewStore() *Store {
	return &Store{items: make(map[int]Todo)}
}

func (s *Store) List() []Todo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Todo, 0, len(s.items))
	for _, v := range s.items {
		out = append(out, v)
	}
	return out
}

func (s *Store) Create(title string) Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	t := Todo{ID: s.nextID, Title: title}
	s.items[t.ID] = t
	return t
}

func (s *Store) Get(id int) (Todo, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.items[id]
	return t, ok
}

func (s *Store) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return false
	}
	delete(s.items, id)
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func newRouter() http.Handler {
	store := NewStore()
	r := chi.NewRouter()
	// Chi 自带 RequestID / Logger / Recover，比 Gin 少写不少样板
	r.Use(middleware.RequestID, middleware.Logger, middleware.Recoverer)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/todos", func(w http.ResponseWriter, req *http.Request) {
			writeJSON(w, http.StatusOK, store.List())
		})
		r.Post("/todos", func(w http.ResponseWriter, req *http.Request) {
			var in struct {
				Title string `json:"title"`
			}
			if err := json.NewDecoder(http.MaxBytesReader(w, req.Body, 1<<20)).Decode(&in); err != nil || in.Title == "" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"code": "BAD_REQUEST"})
				return
			}
			writeJSON(w, http.StatusCreated, store.Create(in.Title))
		})
		r.Get("/todos/{id}", func(w http.ResponseWriter, req *http.Request) {
			id, err := strconv.Atoi(chi.URLParam(req, "id"))
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"code": "BAD_REQUEST"})
				return
			}
			todo, ok := store.Get(id)
			if !ok {
				writeJSON(w, http.StatusNotFound, map[string]string{"code": "NOT_FOUND"})
				return
			}
			writeJSON(w, http.StatusOK, todo)
		})
		r.Delete("/todos/{id}", func(w http.ResponseWriter, req *http.Request) {
			id, err := strconv.Atoi(chi.URLParam(req, "id"))
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"code": "BAD_REQUEST"})
				return
			}
			if !store.Delete(id) {
				writeJSON(w, http.StatusNotFound, map[string]string{"code": "NOT_FOUND"})
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
	})
	return r
}

func main() {
	_ = http.ListenAndServe(":8080", newRouter())
}

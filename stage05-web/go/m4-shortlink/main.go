package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/google/uuid"
)

type Link struct {
	Code   string `json:"code"`
	URL    string `json:"url"`
	Clicks int    `json:"clicks"`
}

type Store struct {
	mu    sync.RWMutex
	links map[string]*Link
}

func NewStore() *Store {
	return &Store{links: make(map[string]*Link)}
}

func (s *Store) Create(rawURL string) (Link, error) {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return Link{}, errInvalidURL
	}
	code := strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
	s.mu.Lock()
	defer s.mu.Unlock()
	for {
		if _, exists := s.links[code]; !exists {
			break
		}
		code = strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
	}
	link := Link{Code: code, URL: rawURL}
	s.links[code] = &link
	return link, nil
}

func (s *Store) Resolve(code string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	link, ok := s.links[code]
	if !ok {
		return "", false
	}
	link.Clicks++
	return link.URL, true
}

func (s *Store) Stats(code string) (Link, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	link, ok := s.links[code]
	if !ok {
		return Link{}, false
	}
	return *link, true
}

func newRouter() http.Handler {
	store := NewStore()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /links", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, "invalid json")
			return
		}
		link, err := store.Create(in.URL)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, "invalid url")
			return
		}
		writeJSON(w, http.StatusCreated, link)
	})
	mux.HandleFunc("GET /links/{code}/stats", func(w http.ResponseWriter, r *http.Request) {
		link, ok := store.Stats(r.PathValue("code"))
		if !ok {
			writeJSON(w, http.StatusNotFound, "not found")
			return
		}
		writeJSON(w, http.StatusOK, link)
	})
	mux.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
		target, ok := store.Resolve(r.PathValue("code"))
		if !ok {
			writeJSON(w, http.StatusNotFound, "not found")
			return
		}
		http.Redirect(w, r, target, http.StatusFound)
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func main() {
	_ = http.ListenAndServe(":8080", newRouter())
}

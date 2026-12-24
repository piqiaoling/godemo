package service

import (
	"errors"
	"strings"
	"sync"
	"time"
)

var (
	ErrNotFound = errors.New("bookmark not found")
	ErrInvalid  = errors.New("url and title are required")
)

type Bookmark struct {
	ID        int64     `json:"id"`
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}

type Page struct {
	Items    []Bookmark `json:"items"`
	Total    int        `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"page_size"`
}

type Service struct {
	mu     sync.RWMutex
	nextID int64
	items  map[int64]Bookmark
}

func New() *Service {
	return &Service{items: make(map[int64]Bookmark)}
}

func (s *Service) Create(url, title string) (Bookmark, error) {
	if strings.TrimSpace(url) == "" || strings.TrimSpace(title) == "" {
		return Bookmark{}, ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	b := Bookmark{
		ID:        s.nextID,
		URL:       strings.TrimSpace(url),
		Title:     strings.TrimSpace(title),
		CreatedAt: time.Now().UTC(),
	}
	s.items[b.ID] = b
	return b, nil
}

func (s *Service) Get(id int64) (Bookmark, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.items[id]
	if !ok {
		return Bookmark{}, ErrNotFound
	}
	return b, nil
}

func (s *Service) Delete(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return ErrNotFound
	}
	delete(s.items, id)
	return nil
}

func (s *Service) List(page, pageSize int) Page {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	all := make([]Bookmark, 0, len(s.items))
	for _, b := range s.items {
		all = append(all, b)
	}
	// 按 ID 升序，保证分页稳定
	for i := 1; i < len(all); i++ {
		for j := i; j > 0 && all[j].ID < all[j-1].ID; j-- {
			all[j], all[j-1] = all[j-1], all[j]
		}
	}
	start := (page - 1) * pageSize
	if start >= len(all) {
		return Page{Items: []Bookmark{}, Total: len(all), Page: page, PageSize: pageSize}
	}
	end := min(start+pageSize, len(all))
	return Page{Items: all[start:end], Total: len(all), Page: page, PageSize: pageSize}
}

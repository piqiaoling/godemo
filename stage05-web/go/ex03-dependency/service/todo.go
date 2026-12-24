package service

import (
	"errors"
	"strings"
)

var (
	ErrNotFound     = errors.New("todo not found")
	ErrInvalidTitle = errors.New("title is required")
)

type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// Repository 由 service 定义，实现方不依赖 HTTP 框架。
type Repository interface {
	List() []Todo
	Create(title string) Todo
	Get(id int) (Todo, bool)
	Delete(id int) bool
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List() []Todo {
	return s.repo.List()
}

func (s *Service) Create(title string) (Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Todo{}, ErrInvalidTitle
	}
	return s.repo.Create(title), nil
}

func (s *Service) Get(id int) (Todo, error) {
	t, ok := s.repo.Get(id)
	if !ok {
		return Todo{}, ErrNotFound
	}
	return t, nil
}

func (s *Service) Delete(id int) error {
	if !s.repo.Delete(id) {
		return ErrNotFound
	}
	return nil
}

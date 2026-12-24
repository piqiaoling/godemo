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
	ID    int
	Title string
	Done  bool
}

// Repository 由使用方（service）定义，memory 或 fake 实现均无需导入 service 之外的 HTTP 层。
type Repository interface {
	List() []Todo
	Create(title string) Todo
	Get(id int) (Todo, bool)
	Delete(id int) bool
}

type TodoService struct {
	repo Repository
}

func NewTodoService(repo Repository) *TodoService {
	return &TodoService{repo: repo}
}

func (s *TodoService) List() []Todo {
	return s.repo.List()
}

func (s *TodoService) Create(title string) (Todo, error) {
	if strings.TrimSpace(title) == "" {
		return Todo{}, ErrInvalidTitle
	}
	return s.repo.Create(strings.TrimSpace(title)), nil
}

func (s *TodoService) Get(id int) (Todo, error) {
	todo, ok := s.repo.Get(id)
	if !ok {
		return Todo{}, ErrNotFound
	}
	return todo, nil
}

func (s *TodoService) Delete(id int) error {
	if !s.repo.Delete(id) {
		return ErrNotFound
	}
	return nil
}

package repository

import (
	"sync"

	"godemo/stage04-stdlib/go/ex05-jsonapi/internal/service"
)

type MemoryRepo struct {
	mu     sync.RWMutex
	nextID int
	items  map[int]service.Todo
}

func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{items: make(map[int]service.Todo)}
}

func (r *MemoryRepo) List() []service.Todo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]service.Todo, 0, len(r.items))
	for _, v := range r.items {
		out = append(out, v)
	}
	return out
}

func (r *MemoryRepo) Create(title string) service.Todo {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	t := service.Todo{ID: r.nextID, Title: title}
	r.items[t.ID] = t
	return t
}

func (r *MemoryRepo) Get(id int) (service.Todo, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.items[id]
	return t, ok
}

func (r *MemoryRepo) Delete(id int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return false
	}
	delete(r.items, id)
	return true
}

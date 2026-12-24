package main

import (
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title" binding:"required"`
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

func newRouter() *gin.Engine {
	r := gin.New()
	r.Use(requestIDMiddleware(), loggingMiddleware(), recoveryMiddleware(), errorMiddleware())

	store := NewStore()
	v1 := r.Group("/api/v1")
	{
		v1.GET("/todos", func(c *gin.Context) {
			c.JSON(http.StatusOK, store.List())
		})
		v1.POST("/todos", func(c *gin.Context) {
			var in struct {
				Title string `json:"title" binding:"required"`
			}
			// ShouldBindJSON 不会自动返回 400，由调用方决定如何响应
			if err := c.ShouldBindJSON(&in); err != nil {
				_ = c.Error(newAppError(http.StatusBadRequest, "BAD_REQUEST", "title is required"))
				return
			}
			c.JSON(http.StatusCreated, store.Create(strings.TrimSpace(in.Title)))
		})
		v1.GET("/todos/:id", func(c *gin.Context) {
			id, err := strconv.Atoi(c.Param("id"))
			if err != nil {
				_ = c.Error(newAppError(http.StatusBadRequest, "BAD_REQUEST", "invalid id"))
				return
			}
			todo, ok := store.Get(id)
			if !ok {
				_ = c.Error(newAppError(http.StatusNotFound, "NOT_FOUND", "todo not found"))
				return
			}
			c.JSON(http.StatusOK, todo)
		})
		v1.DELETE("/todos/:id", func(c *gin.Context) {
			id, err := strconv.Atoi(c.Param("id"))
			if err != nil {
				_ = c.Error(newAppError(http.StatusBadRequest, "BAD_REQUEST", "invalid id"))
				return
			}
			if !store.Delete(id) {
				_ = c.Error(newAppError(http.StatusNotFound, "NOT_FOUND", "todo not found"))
				return
			}
			c.Status(http.StatusNoContent)
		})
	}
	return r
}

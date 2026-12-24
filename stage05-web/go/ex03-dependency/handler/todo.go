package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"godemo/stage05-web/go/ex03-dependency/service"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	v1 := r.Group("/api/v1")
	{
		v1.GET("/todos", func(c *gin.Context) {
			c.JSON(http.StatusOK, h.svc.List())
		})
		v1.POST("/todos", func(c *gin.Context) {
			var in struct {
				Title string `json:"title"`
			}
			if err := c.ShouldBindJSON(&in); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": "BAD_REQUEST", "message": "invalid body"})
				return
			}
			todo, err := h.svc.Create(in.Title)
			if errors.Is(err, service.ErrInvalidTitle) {
				c.JSON(http.StatusBadRequest, gin.H{"code": "BAD_REQUEST", "message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, todo)
		})
		v1.GET("/todos/:id", h.get)
		v1.DELETE("/todos/:id", h.delete)
	}
	return r
}

func parseID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "BAD_REQUEST", "message": "invalid id"})
		return 0, false
	}
	return id, true
}

func (h *Handler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	todo, err := h.svc.Get(id)
	if errors.Is(err, service.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"code": "NOT_FOUND", "message": "todo not found"})
		return
	}
	c.JSON(http.StatusOK, todo)
}

func (h *Handler) delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(id); errors.Is(err, service.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"code": "NOT_FOUND", "message": "todo not found"})
		return
	}
	c.Status(http.StatusNoContent)
}

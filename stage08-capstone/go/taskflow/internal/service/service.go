package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"godemo/stage08-capstone/go/taskflow/internal/apperr"
	"godemo/stage08-capstone/go/taskflow/internal/auth"
	"godemo/stage08-capstone/go/taskflow/internal/dto"
	"godemo/stage08-capstone/go/taskflow/internal/events"
	"godemo/stage08-capstone/go/taskflow/internal/model"
	"godemo/stage08-capstone/go/taskflow/internal/repository"
)

type Store interface {
	CreateUser(ctx context.Context, email, name, hash string) (model.User, error)
	GetUserByEmail(ctx context.Context, email string) (model.User, error)
	GetUserByID(ctx context.Context, id int64) (model.User, error)
	CreateTask(ctx context.Context, t model.Task, tags []string) (model.Task, error)
	GetTask(ctx context.Context, userID, id int64) (model.Task, error)
	ListTasks(ctx context.Context, userID int64, f repository.ListFilter) (model.Page[model.Task], error)
	UpdateTask(ctx context.Context, userID, id int64, p repository.TaskPatch) (model.Task, error)
	DeleteTask(ctx context.Context, userID, id int64) error
	Stats(ctx context.Context, userID int64) (model.Stats, error)
}

type Service struct {
	store     Store
	bus       *events.Bus
	jwtSecret string
	tokenTTL  time.Duration
	cacheTTL  time.Duration

	mu    sync.Mutex
	stats map[int64]cachedStats
}

type cachedStats struct {
	value     model.Stats
	expiresAt time.Time
}

func New(store Store, bus *events.Bus, jwtSecret string) *Service {
	return &Service{
		store:     store,
		bus:       bus,
		jwtSecret: jwtSecret,
		tokenTTL:  24 * time.Hour,
		cacheTTL:  5 * time.Second,
		stats:     make(map[int64]cachedStats),
	}
}

func (s *Service) invalidateStats(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.stats, userID)
}

func (s *Service) Register(ctx context.Context, req dto.RegisterReq) (dto.UserOut, error) {
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return dto.UserOut{}, err
	}
	u, err := s.store.CreateUser(ctx, strings.ToLower(req.Email), req.Name, hash)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return dto.UserOut{}, apperr.Conflict
		}
		return dto.UserOut{}, err
	}
	return dto.UserOut{ID: u.ID, Email: u.Email, Name: u.Name}, nil
}

func (s *Service) Login(ctx context.Context, req dto.LoginReq) (dto.LoginOut, error) {
	u, err := s.store.GetUserByEmail(ctx, strings.ToLower(req.Email))
	if errors.Is(err, repository.ErrNotFound) {
		return dto.LoginOut{}, apperr.Unauthorized
	}
	if err != nil {
		return dto.LoginOut{}, err
	}
	if err := auth.CheckPassword(u.PasswordHash, req.Password); err != nil {
		return dto.LoginOut{}, apperr.Unauthorized
	}
	token, err := auth.IssueToken(s.jwtSecret, u.ID, s.tokenTTL)
	if err != nil {
		return dto.LoginOut{}, err
	}
	return dto.LoginOut{Token: token, User: dto.UserOut{ID: u.ID, Email: u.Email, Name: u.Name}}, nil
}

func (s *Service) GetUser(ctx context.Context, id int64) (dto.UserOut, error) {
	u, err := s.store.GetUserByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return dto.UserOut{}, apperr.Unauthorized
	}
	return dto.UserOut{ID: u.ID, Email: u.Email, Name: u.Name}, err
}

func toTaskOut(t model.Task) dto.TaskOut {
	tags := t.Tags
	if tags == nil {
		tags = []string{}
	}
	return dto.TaskOut{
		ID: t.ID, Title: t.Title, Description: t.Description, Status: t.Status,
		Priority: t.Priority, DueAt: t.DueAt, Tags: tags,
		CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
	}
}

func validStatus(status string) bool {
	return status == model.StatusTodo || status == model.StatusInProgress || status == model.StatusCompleted
}

func (s *Service) CreateTask(ctx context.Context, userID int64, req dto.TaskReq) (dto.TaskOut, error) {
	status := req.Status
	if status == "" {
		status = model.StatusTodo
	}
	if !validStatus(status) {
		return dto.TaskOut{}, apperr.BadRequest("非法状态")
	}
	t, err := s.store.CreateTask(ctx, model.Task{
		UserID: userID, Title: strings.TrimSpace(req.Title), Description: req.Description,
		Status: status, Priority: req.Priority, DueAt: req.DueAt,
	}, req.Tags)
	if err != nil {
		return dto.TaskOut{}, err
	}
	s.invalidateStats(userID)
	if status == model.StatusCompleted {
		s.bus.Publish(events.Event{Type: "task.completed", UserID: userID, TaskID: t.ID, Title: t.Title})
	}
	return toTaskOut(t), nil
}

func (s *Service) GetTask(ctx context.Context, userID, id int64) (dto.TaskOut, error) {
	t, err := s.store.GetTask(ctx, userID, id)
	if errors.Is(err, repository.ErrNotFound) {
		return dto.TaskOut{}, apperr.NotFound
	}
	return toTaskOut(t), err
}

func (s *Service) ListTasks(ctx context.Context, userID int64, f repository.ListFilter) (model.Page[dto.TaskOut], error) {
	if f.Status != "" && !validStatus(f.Status) {
		return model.Page[dto.TaskOut]{}, apperr.BadRequest("非法状态")
	}
	p, err := s.store.ListTasks(ctx, userID, f)
	if err != nil {
		return model.Page[dto.TaskOut]{}, err
	}
	out := make([]dto.TaskOut, 0, len(p.Items))
	for _, t := range p.Items {
		out = append(out, toTaskOut(t))
	}
	return model.Page[dto.TaskOut]{Items: out, Total: p.Total, Page: p.Page, PageSize: p.PageSize}, nil
}

func (s *Service) UpdateTask(ctx context.Context, userID, id int64, p dto.TaskPatch) (dto.TaskOut, error) {
	patch := repository.TaskPatch{}
	if p.Title != nil {
		v := strings.TrimSpace(*p.Title)
		if v == "" {
			return dto.TaskOut{}, apperr.BadRequest("标题不能为空")
		}
		patch.Title = &v
	}
	if p.Description != nil {
		patch.Description = p.Description
	}
	if p.Status != nil {
		if !validStatus(*p.Status) {
			return dto.TaskOut{}, apperr.BadRequest("非法状态")
		}
		patch.Status = p.Status
	}
	if p.Priority != nil {
		patch.Priority = p.Priority
	}
	if p.DueAt != nil {
		patch.DueAt = p.DueAt
	}
	if p.Tags != nil {
		patch.Tags = p.Tags
	}
	t, err := s.store.UpdateTask(ctx, userID, id, patch)
	if errors.Is(err, repository.ErrNotFound) {
		return dto.TaskOut{}, apperr.NotFound
	}
	if err != nil {
		return dto.TaskOut{}, err
	}
	s.invalidateStats(userID)
	if p.Status != nil && *p.Status == model.StatusCompleted {
		s.bus.Publish(events.Event{Type: "task.completed", UserID: userID, TaskID: t.ID, Title: t.Title})
	}
	return toTaskOut(t), nil
}

func (s *Service) DeleteTask(ctx context.Context, userID, id int64) error {
	err := s.store.DeleteTask(ctx, userID, id)
	if errors.Is(err, repository.ErrNotFound) {
		return apperr.NotFound
	}
	s.invalidateStats(userID)
	return err
}

func (s *Service) Stats(ctx context.Context, userID int64) (model.Stats, error) {
	s.mu.Lock()
	c, ok := s.stats[userID]
	s.mu.Unlock()
	if ok && time.Now().Before(c.expiresAt) {
		return c.value, nil
	}
	v, err := s.store.Stats(ctx, userID)
	if err != nil {
		return model.Stats{}, err
	}
	s.mu.Lock()
	s.stats[userID] = cachedStats{value: v, expiresAt: time.Now().Add(s.cacheTTL)}
	s.mu.Unlock()
	return v, nil
}

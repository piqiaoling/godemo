package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"godemo/stage08-capstone/go/taskflow/internal/model"
)

var ErrNotFound = errors.New("not found")

const timeLayout = time.RFC3339

type Repo struct {
	db *sql.DB
}

func Open(dsn string) (*Repo, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	_, err = db.Exec(`
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'todo',
    priority INTEGER NOT NULL DEFAULT 0,
    due_at TEXT,
    completed_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_tasks_user ON tasks(user_id);
CREATE TABLE IF NOT EXISTS tags (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    UNIQUE(user_id, name)
);
CREATE TABLE IF NOT EXISTS task_tags (
    task_id INTEGER NOT NULL,
    tag_id INTEGER NOT NULL,
    PRIMARY KEY(task_id, tag_id)
);`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Repo{db: db}, nil
}

func (r *Repo) Close() error { return r.db.Close() }

func (r *Repo) CreateUser(ctx context.Context, email, name, hash string) (model.User, error) {
	now := time.Now().UTC().Format(timeLayout)
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO users (email, name, password_hash, created_at) VALUES (?, ?, ?, ?)",
		email, name, hash, now)
	if err != nil {
		return model.User{}, err
	}
	id, err := res.LastInsertId()
	return model.User{ID: id, Email: email, Name: name, PasswordHash: hash}, err
}

func (r *Repo) GetUserByEmail(ctx context.Context, email string) (model.User, error) {
	var u model.User
	var created string
	err := r.db.QueryRowContext(ctx,
		"SELECT id, email, name, password_hash, created_at FROM users WHERE email = ?", email).
		Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, err
	}
	u.CreatedAt, _ = time.Parse(timeLayout, created)
	return u, nil
}

func (r *Repo) GetUserByID(ctx context.Context, id int64) (model.User, error) {
	var u model.User
	var created string
	err := r.db.QueryRowContext(ctx,
		"SELECT id, email, name, password_hash, created_at FROM users WHERE id = ?", id).
		Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	return u, err
}

func (r *Repo) setTags(ctx context.Context, tx *sql.Tx, userID, taskID int64, tags []string) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM task_tags WHERE task_id = ?", taskID); err != nil {
		return err
	}
	seen := make(map[string]bool)
	for _, name := range tags {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO tags (user_id, name) VALUES (?, ?)", userID, name); err != nil {
			return err
		}
		var tagID int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM tags WHERE user_id = ? AND name = ?", userID, name).Scan(&tagID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO task_tags (task_id, tag_id) VALUES (?, ?)", taskID, tagID); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repo) loadTags(ctx context.Context, tasks []model.Task) error {
	if len(tasks) == 0 {
		return nil
	}
	ids := make([]string, len(tasks))
	byID := make(map[int64]int, len(tasks))
	for i := range tasks {
		tasks[i].Tags = []string{}
		ids[i] = fmt.Sprint(tasks[i].ID)
		byID[tasks[i].ID] = i
	}
	q := "SELECT tt.task_id, t.name FROM task_tags tt JOIN tags t ON t.id = tt.tag_id WHERE tt.task_id IN (" + strings.Join(ids, ",") + ") ORDER BY t.name"
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var taskID int64
		var name string
		if err := rows.Scan(&taskID, &name); err != nil {
			return err
		}
		if idx, ok := byID[taskID]; ok {
			tasks[idx].Tags = append(tasks[idx].Tags, name)
		}
	}
	return rows.Err()
}

func formatTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC().Format(timeLayout)
}

func parseTime(s sql.NullString) *time.Time {
	if !s.Valid {
		return nil
	}
	t, err := time.Parse(timeLayout, s.String)
	if err != nil {
		return nil
	}
	return &t
}

func (r *Repo) CreateTask(ctx context.Context, t model.Task, tags []string) (model.Task, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Task{}, err
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	status := t.Status
	if status == "" {
		status = model.StatusTodo
	}
	var completed any
	if status == model.StatusCompleted {
		completed = now.Format(timeLayout)
	}
	res, err := tx.ExecContext(ctx,
		`INSERT INTO tasks (user_id, title, description, status, priority, due_at, completed_at, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.UserID, t.Title, t.Description, status, t.Priority, formatTime(t.DueAt), completed,
		now.Format(timeLayout), now.Format(timeLayout))
	if err != nil {
		return model.Task{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.Task{}, err
	}
	if err := r.setTags(ctx, tx, t.UserID, id, tags); err != nil {
		return model.Task{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.Task{}, err
	}
	t.ID = id
	t.Status = status
	t.CreatedAt, t.UpdatedAt = now, now
	t.Tags = tags
	return t, nil
}

func (r *Repo) GetTask(ctx context.Context, userID, id int64) (model.Task, error) {
	var t model.Task
	var due, completed, created, updated sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, title, description, status, priority, due_at, created_at, updated_at
		 FROM tasks WHERE id = ? AND user_id = ?`, id, userID).
		Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Status, &t.Priority, &due, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Task{}, ErrNotFound
	}
	if err != nil {
		return model.Task{}, err
	}
	_ = completed
	t.DueAt = parseTime(due)
	t.CreatedAt, _ = time.Parse(timeLayout, created.String)
	t.UpdatedAt, _ = time.Parse(timeLayout, updated.String)
	tasks := []model.Task{t}
	if err := r.loadTags(ctx, tasks); err != nil {
		return model.Task{}, err
	}
	return tasks[0], nil
}

type ListFilter struct {
	Status   string
	Tag      string
	Sort     string
	Page     int
	PageSize int
}

func (r *Repo) ListTasks(ctx context.Context, userID int64, f ListFilter) (model.Page[model.Task], error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 || f.PageSize > 100 {
		f.PageSize = 20
	}
	where := []string{"user_id = ?"}
	args := []any{userID}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	if f.Tag != "" {
		where = append(where, `EXISTS (SELECT 1 FROM task_tags tt JOIN tags t ON t.id = tt.tag_id
			WHERE tt.task_id = tasks.id AND t.name = ?)`)
		args = append(args, f.Tag)
	}
	clause := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tasks WHERE "+clause, args...).Scan(&total); err != nil {
		return model.Page[model.Task]{}, err
	}
	order := "id DESC"
	switch f.Sort {
	case "priority":
		order = "priority DESC, id DESC"
	case "due_at":
		order = "due_at ASC, id DESC"
	}
	q := `SELECT id, user_id, title, description, status, priority, due_at, created_at, updated_at
		FROM tasks WHERE ` + clause + " ORDER BY " + order + " LIMIT ? OFFSET ?"
	rows, err := r.db.QueryContext(ctx, q, append(args, f.PageSize, (f.Page-1)*f.PageSize)...)
	if err != nil {
		return model.Page[model.Task]{}, err
	}
	defer rows.Close()
	items := make([]model.Task, 0)
	for rows.Next() {
		var t model.Task
		var due, created, updated sql.NullString
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Status, &t.Priority, &due, &created, &updated); err != nil {
			return model.Page[model.Task]{}, err
		}
		t.DueAt = parseTime(due)
		t.CreatedAt, _ = time.Parse(timeLayout, created.String)
		t.UpdatedAt, _ = time.Parse(timeLayout, updated.String)
		items = append(items, t)
	}
	if err := rows.Err(); err != nil {
		return model.Page[model.Task]{}, err
	}
	if err := r.loadTags(ctx, items); err != nil {
		return model.Page[model.Task]{}, err
	}
	return model.Page[model.Task]{Items: items, Total: total, Page: f.Page, PageSize: f.PageSize}, nil
}

type TaskPatch struct {
	Title       *string
	Description *string
	Status      *string
	Priority    *int
	DueAt       **time.Time
	Tags        *[]string
}

func (r *Repo) UpdateTask(ctx context.Context, userID, id int64, p TaskPatch) (model.Task, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Task{}, err
	}
	defer tx.Rollback()
	sets := []string{}
	args := []any{}
	if p.Title != nil {
		sets = append(sets, "title = ?")
		args = append(args, *p.Title)
	}
	if p.Description != nil {
		sets = append(sets, "description = ?")
		args = append(args, *p.Description)
	}
	if p.Status != nil {
		sets = append(sets, "status = ?")
		args = append(args, *p.Status)
		if *p.Status == model.StatusCompleted {
			sets = append(sets, "completed_at = ?")
			args = append(args, time.Now().UTC().Format(timeLayout))
		}
	}
	if p.Priority != nil {
		sets = append(sets, "priority = ?")
		args = append(args, *p.Priority)
	}
	if p.DueAt != nil {
		sets = append(sets, "due_at = ?")
		args = append(args, formatTime(*p.DueAt))
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = ?")
		args = append(args, time.Now().UTC().Format(timeLayout))
		args = append(args, id, userID)
		q := "UPDATE tasks SET " + strings.Join(sets, ", ") + " WHERE id = ? AND user_id = ?"
		res, err := tx.ExecContext(ctx, q, args...)
		if err != nil {
			return model.Task{}, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return model.Task{}, err
		}
		if n == 0 {
			return model.Task{}, ErrNotFound
		}
	}
	if p.Tags != nil {
		if _, err := tx.ExecContext(ctx, "DELETE FROM task_tags WHERE task_id = ? AND task_id IN (SELECT id FROM tasks WHERE user_id = ?)", id, userID); err != nil {
			return model.Task{}, err
		}
		var count int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM tasks WHERE id = ? AND user_id = ?", id, userID).Scan(&count); err != nil {
			return model.Task{}, err
		}
		if count == 0 {
			return model.Task{}, ErrNotFound
		}
		if err := r.setTags(ctx, tx, userID, id, *p.Tags); err != nil {
			return model.Task{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return model.Task{}, err
	}
	return r.GetTask(ctx, userID, id)
}

func (r *Repo) DeleteTask(ctx context.Context, userID, id int64) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM tasks WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	_, err = r.db.ExecContext(ctx, "DELETE FROM task_tags WHERE task_id = ?", id)
	return err
}

func (r *Repo) Stats(ctx context.Context, userID int64) (model.Stats, error) {
	var s model.Stats
	err := r.db.QueryRowContext(ctx,
		`SELECT
			COUNT(CASE WHEN status = 'completed' AND date(completed_at) = date('now') THEN 1 END),
			COUNT(CASE WHEN status != 'completed' AND due_at IS NOT NULL AND due_at < ? THEN 1 END)
		 FROM tasks WHERE user_id = ?`,
		time.Now().UTC().Format(timeLayout), userID).Scan(&s.CompletedToday, &s.Overdue)
	return s, err
}

func (r *Repo) CreateNotification(ctx context.Context, userID, taskID int64, msg string) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO notifications (user_id, task_id, message, created_at) VALUES (?, ?, ?, ?)",
		userID, taskID, msg, time.Now().UTC().Format(timeLayout))
	return err
}

package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("todo not found")

type Todo struct {
	ID          int64
	Title       string
	Description sql.NullString // 演示 NULL 处理
	Done        bool
}

type Repo struct {
	db *sql.DB
}

func NewRepo(dsn string) (*Repo, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// 连接池四件套
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS todos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT,
		done INTEGER NOT NULL DEFAULT 0
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Repo{db: db}, nil
}

func (r *Repo) Close() error {
	return r.db.Close()
}

// WithTx 在事务中执行 fn；提交或回滚后再调用 Rollback 是空操作，所以可无条件 defer。
func (r *Repo) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repo) Create(ctx context.Context, title string, desc *string) (int64, error) {
	var id int64
	err := r.WithTx(ctx, func(tx *sql.Tx) error {
		var d any
		if desc != nil {
			d = *desc
		}
		res, err := tx.ExecContext(ctx,
			"INSERT INTO todos (title, description, done) VALUES (?, ?, 0)", title, d)
		if err != nil {
			return err
		}
		id, err = res.LastInsertId()
		return err
	})
	return id, err
}

func scanTodo(row interface{ Scan(...any) error }) (Todo, error) {
	var t Todo
	var done int
	err := row.Scan(&t.ID, &t.Title, &t.Description, &done)
	if errors.Is(err, sql.ErrNoRows) {
		return Todo{}, ErrNotFound
	}
	if err != nil {
		return Todo{}, err
	}
	t.Done = done != 0
	return t, nil
}

func (r *Repo) Get(ctx context.Context, id int64) (Todo, error) {
	return scanTodo(r.db.QueryRowContext(ctx,
		"SELECT id, title, description, done FROM todos WHERE id = ?", id))
}

func (r *Repo) List(ctx context.Context) ([]Todo, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, title, description, done FROM todos ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Todo
	for rows.Next() {
		t, err := scanTodo(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *Repo) MarkDone(ctx context.Context, id int64) error {
	return r.WithTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE todos SET done = 1 WHERE id = ?", id)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("%w: %d", ErrNotFound, id)
		}
		return nil
	})
}

package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("备忘录不存在")

type Note struct {
	ID        int64
	Title     string
	Body      sql.NullString
	CreatedAt time.Time
}

type Repo struct {
	db *sql.DB
}

func NewRepo(dsn string) (*Repo, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// SQLite 同一时刻只宜有一个写连接
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS notes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		body TEXT,
		created_at TEXT NOT NULL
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

func (r *Repo) Create(ctx context.Context, title string, body *string) (int64, error) {
	var b any
	if body != nil {
		b = *body
	}
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO notes (title, body, created_at) VALUES (?, ?, ?)",
		title, b, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repo) Get(ctx context.Context, id int64) (Note, error) {
	var n Note
	var created string
	err := r.db.QueryRowContext(ctx,
		"SELECT id, title, body, created_at FROM notes WHERE id = ?", id).
		Scan(&n.ID, &n.Title, &n.Body, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return Note{}, ErrNotFound
	}
	if err != nil {
		return Note{}, err
	}
	n.CreatedAt, err = time.Parse(time.RFC3339, created)
	return n, err
}

func (r *Repo) List(ctx context.Context) ([]Note, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, title, body, created_at FROM notes ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Note
	for rows.Next() {
		var n Note
		var created string
		if err := rows.Scan(&n.ID, &n.Title, &n.Body, &created); err != nil {
			return nil, err
		}
		n.CreatedAt, err = time.Parse(time.RFC3339, created)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (r *Repo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM notes WHERE id = ?", id)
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
}

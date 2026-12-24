package main

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

func TestUpAndDown(t *testing.T) {
	db, err := sql.Open("sqlite", "file:ex02_migrations_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := Up(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO todos (title, done) VALUES ('x', 1)"); err != nil {
		t.Fatalf("升级后应存在 done 列: %v", err)
	}
	if v, dirty, err := Version(db); err != nil || v != 2 || dirty {
		t.Fatalf("version=%d dirty=%v err=%v", v, dirty, err)
	}
	if err := Up(db); err != nil {
		t.Fatalf("重复 Up 应无变化: %v", err)
	}
	if err := Down(db, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO todos (title) VALUES ('y')"); err != nil {
		t.Fatalf("回滚到版本 1 后应无 done 列: %v", err)
	}
	if err := Down(db, 0); err != nil && !errors.Is(err, migrate.ErrNilVersion) {
		t.Fatalf("全部回滚: %v", err)
	}
	if _, dirty, err := Version(db); !errors.Is(err, migrate.ErrNilVersion) || dirty {
		t.Fatalf("期望 NilVersion, dirty=false, 得到 err=%v dirty=%v", err, dirty)
	}
}

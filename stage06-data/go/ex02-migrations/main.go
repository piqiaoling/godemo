package main

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"os"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "modernc.org/sqlite"
)

// 迁移文件由 golang-migrate 管理，命名格式 <version>_<name>.up.sql / .down.sql。
//
//go:embed migrations/*.sql
var migrationsFS embed.FS

func newMigrate(db *sql.DB) (*migrate.Migrate, error) {
	src, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return nil, err
	}
	driver, err := sqlite.WithInstance(db, &sqlite.Config{})
	if err != nil {
		return nil, err
	}
	return migrate.NewWithInstance("iofs", src, "sqlite", driver)
}

// Up 应用全部未执行的迁移，已经是最新时返回 nil。
func Up(db *sql.DB) error {
	m, err := newMigrate(db)
	if err != nil {
		return err
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}

// Down 回滚 steps 个版本；steps <= 0 时全部回滚。
func Down(db *sql.DB, steps int) error {
	m, err := newMigrate(db)
	if err != nil {
		return err
	}
	if steps <= 0 {
		err = m.Down()
	} else {
		err = m.Steps(-steps)
	}
	if errors.Is(err, migrate.ErrNoChange) {
		return nil
	}
	return err
}

func Version(db *sql.DB) (uint, bool, error) {
	m, err := newMigrate(db)
	if err != nil {
		return 0, false, err
	}
	return m.Version()
}

func main() {
	db, err := sql.Open("sqlite", "migrations.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	if len(os.Args) < 2 {
		fmt.Println("用法: ex02-migrations <up|down|version> [steps]")
		return
	}
	switch os.Args[1] {
	case "up":
		fmt.Println("up:", Up(db))
	case "down":
		steps := 1
		if len(os.Args) > 2 {
			fmt.Sscanf(os.Args[2], "%d", &steps)
		}
		fmt.Println("down:", Down(db, steps))
	case "version":
		v, dirty, err := Version(db)
		fmt.Printf("version=%d dirty=%v err=%v\n", v, dirty, err)
	default:
		fmt.Println("未知命令")
	}
}

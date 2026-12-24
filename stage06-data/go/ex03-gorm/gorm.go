package main

import (
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type User struct {
	ID    uint   `gorm:"primaryKey;autoIncrement"`
	Name  string `gorm:"not null;size:100"`
	Todos []Todo `gorm:"foreignKey:UserID"`
}

type Todo struct {
	ID     uint `gorm:"primaryKey;autoIncrement"`
	UserID uint
	Title  string `gorm:"not null;size:200"`
	Done   bool
}

// Open 用 SQL Server 驱动打开数据库，并开启 SQL 日志便于观察生成的 T-SQL。
// DSN 示例:
//
//	sqlserver://sa:Your_password123@localhost:1433?database=godemo&encrypt=disable
func Open(dsn string) (*gorm.DB, error) {
	return gorm.Open(sqlserver.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
}

// CreateUserWithTodos 演示一对多关联写入。
func CreateUserWithTodos(db *gorm.DB, name string, titles ...string) (User, error) {
	u := User{Name: name}
	for _, title := range titles {
		u.Todos = append(u.Todos, Todo{Title: title})
	}
	err := db.Create(&u).Error
	return u, err
}

// GetUser 用 Preload 一次加载关联的 Todos，避免 N+1 查询。
func GetUser(db *gorm.DB, id uint) (User, error) {
	var u User
	err := db.Preload("Todos").First(&u, id).Error
	return u, err
}

// SetDone 用 Select 明确指定要更新的列，避免 struct 的 false 零值被 GORM 跳过。
func SetDone(db *gorm.DB, todoID uint, done bool) error {
	return db.Model(&Todo{}).Where("id = ?", todoID).Select("done").Update("done", done).Error
}

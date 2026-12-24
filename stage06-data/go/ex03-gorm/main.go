package main

import (
	"fmt"
	"os"
)

func main() {
	dsn := os.Getenv("MSSQL_DSN")
	if dsn == "" {
		fmt.Println("请设置 MSSQL_DSN，例如:")
		fmt.Println("  sqlserver://sa:Your_password123@localhost:1433?database=godemo&encrypt=disable")
		return
	}
	db, err := Open(dsn)
	if err != nil {
		panic(err)
	}
	u, err := CreateUserWithTodos(db, "Alice", "学 GORM", "学 SQL Server")
	if err != nil {
		panic(err)
	}
	got, err := GetUser(db, u.ID)
	if err != nil {
		panic(err)
	}
	fmt.Printf("user=%s todos=%d\n", got.Name, len(got.Todos))
}

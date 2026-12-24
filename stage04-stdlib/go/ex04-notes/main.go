package main

import (
	"context"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("用法: notes <add|get|delete> <标题|id> [正文]")
		return
	}
	repo, err := NewRepo("notes.db")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer repo.Close()
	ctx := context.Background()

	switch os.Args[1] {
	case "add":
		var body *string
		if len(os.Args) > 3 {
			body = &os.Args[3]
		}
		id, err := repo.Create(ctx, os.Args[2], body)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("created id:", id)
	case "get":
		var id int64
		if _, err := fmt.Sscanf(os.Args[2], "%d", &id); err != nil {
			fmt.Fprintln(os.Stderr, "非法 id")
			os.Exit(1)
		}
		n, err := repo.Get(ctx, id)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("%d\t%s\t%s\n", n.ID, n.Title, n.Body.String)
	case "delete":
		var id int64
		if _, err := fmt.Sscanf(os.Args[2], "%d", &id); err != nil {
			fmt.Fprintln(os.Stderr, "非法 id")
			os.Exit(1)
		}
		if err := repo.Delete(ctx, id); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("deleted", id)
	default:
		fmt.Fprintln(os.Stderr, "未知命令")
		os.Exit(1)
	}
}

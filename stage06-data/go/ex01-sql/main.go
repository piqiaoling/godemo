package main

import (
	"context"
	"fmt"
)

func main() {
	r, err := NewRepo("file:ex01_demo?mode=memory&cache=shared")
	if err != nil {
		panic(err)
	}
	defer r.Close()
	ctx := context.Background()
	id, err := r.Create(ctx, "第一条 Todo", nil)
	if err != nil {
		panic(err)
	}
	item, err := r.Get(ctx, id)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v\n", item)
}

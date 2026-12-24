package main

import (
	"context"
	"errors"
	"testing"
)

func TestRepoCRUD(t *testing.T) {
	repo, err := NewRepo("file:notes_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	ctx := context.Background()

	body := "内容"
	id, err := repo.Create(ctx, "标题", &body)
	if err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "标题" || !got.Body.Valid || got.Body.String != "内容" {
		t.Fatalf("got %+v", got)
	}

	// NULL body
	id2, err := repo.Create(ctx, "无正文", nil)
	if err != nil {
		t.Fatal(err)
	}
	got2, err := repo.Get(ctx, id2)
	if err != nil || got2.Body.Valid {
		t.Fatalf("期望 NULL body: %+v, %v", got2, err)
	}

	list, err := repo.List(ctx)
	if err != nil || len(list) != 2 {
		t.Fatalf("List = %v, %v", list, err)
	}
	if err := repo.Delete(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Get(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("期望 ErrNotFound, 得到 %v", err)
	}
	if err := repo.Delete(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("重复删除期望 ErrNotFound, 得到 %v", err)
	}
}

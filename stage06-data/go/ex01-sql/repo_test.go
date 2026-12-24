package main

import (
	"context"
	"errors"
	"testing"
)

func TestRepo(t *testing.T) {
	r, err := NewRepo("file:ex01_sql_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ctx := context.Background()

	desc := "详细说明"
	id, err := r.Create(ctx, "写仓储", &desc)
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.Get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "写仓储" || !got.Description.Valid || got.Description.String != "详细说明" || got.Done {
		t.Fatalf("got %+v", got)
	}
	id2, err := r.Create(ctx, "无描述", nil)
	if err != nil {
		t.Fatal(err)
	}
	got2, err := r.Get(ctx, id2)
	if err != nil || got2.Description.Valid {
		t.Fatalf("期望 NULL description: %+v, %v", got2, err)
	}
	if err := r.MarkDone(ctx, id); err != nil {
		t.Fatal(err)
	}
	got, _ = r.Get(ctx, id)
	if !got.Done {
		t.Fatal("期望 Done=true")
	}
	if _, err := r.Get(ctx, 9999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("期望 ErrNotFound, 得到 %v", err)
	}
	if err := r.MarkDone(ctx, 9999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("期望 ErrNotFound, 得到 %v", err)
	}
	list, err := r.List(ctx)
	if err != nil || len(list) != 2 {
		t.Fatalf("List = %v, %v", list, err)
	}
}

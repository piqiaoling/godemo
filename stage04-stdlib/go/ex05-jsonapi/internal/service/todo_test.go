package service

import (
	"errors"
	"testing"
)

type fakeRepo struct {
	items  map[int]Todo
	nextID int
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{items: make(map[int]Todo)}
}

func (f *fakeRepo) List() []Todo {
	out := make([]Todo, 0, len(f.items))
	for _, v := range f.items {
		out = append(out, v)
	}
	return out
}

func (f *fakeRepo) Create(title string) Todo {
	f.nextID++
	t := Todo{ID: f.nextID, Title: title}
	f.items[t.ID] = t
	return t
}

func (f *fakeRepo) Get(id int) (Todo, bool) {
	t, ok := f.items[id]
	return t, ok
}

func (f *fakeRepo) Delete(id int) bool {
	if _, ok := f.items[id]; !ok {
		return false
	}
	delete(f.items, id)
	return true
}

func TestTodoService(t *testing.T) {
	svc := NewTodoService(newFakeRepo())
	if _, err := svc.Create("   "); !errors.Is(err, ErrInvalidTitle) {
		t.Fatalf("期望 ErrInvalidTitle, 得到 %v", err)
	}
	created, err := svc.Create(" 学习 Go  ")
	if err != nil || created.Title != "学习 Go" {
		t.Fatalf("created = %+v, err = %v", created, err)
	}
	got, err := svc.Get(created.ID)
	if err != nil || got.ID != created.ID {
		t.Fatalf("got = %+v, err = %v", got, err)
	}
	if len(svc.List()) != 1 {
		t.Fatal("期望 1 条记录")
	}
	if err := svc.Delete(created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("期望 ErrNotFound, 得到 %v", err)
	}
	if err := svc.Delete(created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("期望 ErrNotFound, 得到 %v", err)
	}
}

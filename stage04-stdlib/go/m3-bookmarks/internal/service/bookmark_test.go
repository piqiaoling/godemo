package service

import (
	"errors"
	"testing"
)

func TestService(t *testing.T) {
	svc := New()
	if _, err := svc.Create("", "title"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("期望 ErrInvalid, 得到 %v", err)
	}
	for range 5 {
		if _, err := svc.Create("https://example.com", "title"); err != nil {
			t.Fatal(err)
		}
	}
	p := svc.List(2, 2)
	if p.Total != 5 || len(p.Items) != 2 || p.Items[0].ID != 3 {
		t.Fatalf("分页异常: %+v", p)
	}
	if _, err := svc.Get(1); err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(1); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("期望 ErrNotFound, 得到 %v", err)
	}
}

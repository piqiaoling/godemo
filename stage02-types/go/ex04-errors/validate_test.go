package validate

import (
	"errors"
	"testing"
)

func TestValidate(t *testing.T) {
	err := Validate(User{Name: "", Email: "bad", Age: -1})
	if err == nil {
		t.Fatal("期望返回错误")
	}
	if !errors.Is(err, ErrEmpty) {
		t.Fatal("期望 errors.Is 命中 ErrEmpty")
	}
	ve, ok := errors.AsType[*ValidationError](err)
	if !ok || ve.Field != "Name" {
		t.Fatalf("期望取出 Name 字段的 ValidationError，得到 %v, %v", ve, ok)
	}
	if err := Validate(User{Name: "Alice", Email: "a@b.com", Age: 20}); err != nil {
		t.Fatalf("合法输入不应报错: %v", err)
	}
}

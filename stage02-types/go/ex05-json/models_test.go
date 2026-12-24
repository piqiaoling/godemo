package jsondemo

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"testing"
)

func TestUnknownMembers(t *testing.T) {
	data := []byte(`{"name":"Alice","email":"a@b.com","unknown":42}`)
	if _, err := UnmarshalV1(data); err != nil {
		t.Fatalf("v1 默认应忽略未知字段: %v", err)
	}
	if _, err := UnmarshalV2(data); err == nil {
		t.Fatal("v2 开启 RejectUnknownMembers 后应报错")
	}
}

func TestOmitemptyVsOmitzero(t *testing.T) {
	req := CreateUserRequest{Name: "Alice", Email: "a@b.com"}
	b1, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	b2, err := jsonv2.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if string(b1) != `{"name":"Alice","email":"a@b.com"}` {
		t.Fatalf("v1 输出: %s", b1)
	}
	if string(b2) != `{"name":"Alice","email":"a@b.com"}` {
		t.Fatalf("v2 输出: %s", b2)
	}

	zero := 0
	req.Age = &zero
	b, err := jsonv2.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"name":"Alice","email":"a@b.com","age":0}` {
		t.Fatalf("指针字段为 0 时仍应输出: %s", b)
	}
}

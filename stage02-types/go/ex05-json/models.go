package jsondemo

import (
	jsonv1 "encoding/json"
	jsonv2 "encoding/json/v2"
)

// CreateUserRequest 演示 omitempty、omitzero 与指针字段的区别。
// Age 用 *int 才能区分"未传"与"传了 0"。
type CreateUserRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Age     *int   `json:"age,omitempty"`
	Active  bool   `json:"active,omitzero"`
	Address string `json:"address,omitempty"`
}

type CreateUserResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// UnmarshalV1 使用 encoding/json（v1），默认忽略未知字段。
func UnmarshalV1(data []byte) (CreateUserRequest, error) {
	var req CreateUserRequest
	err := jsonv1.Unmarshal(data, &req)
	return req, err
}

// UnmarshalV2 使用 encoding/json/v2 并拒绝未知字段。
func UnmarshalV2(data []byte) (CreateUserRequest, error) {
	var req CreateUserRequest
	err := jsonv2.Unmarshal(data, &req, jsonv2.RejectUnknownMembers(true))
	return req, err
}

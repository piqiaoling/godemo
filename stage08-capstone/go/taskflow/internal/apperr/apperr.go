package apperr

import "net/http"

type AppError struct {
	Status  int
	Code    string
	Message string
}

func (e *AppError) Error() string { return e.Message }

func New(status int, code, msg string) *AppError {
	return &AppError{Status: status, Code: code, Message: msg}
}

var (
	BadRequest   = func(msg string) *AppError { return New(http.StatusBadRequest, "BAD_REQUEST", msg) }
	Unauthorized = New(http.StatusUnauthorized, "UNAUTHORIZED", "未登录或令牌无效")
	Forbidden    = New(http.StatusForbidden, "FORBIDDEN", "无权访问")
	NotFound     = New(http.StatusNotFound, "NOT_FOUND", "资源不存在")
	Conflict     = New(http.StatusConflict, "CONFLICT", "资源已存在")
	TooMany      = New(http.StatusTooManyRequests, "RATE_LIMITED", "请求过于频繁")
)

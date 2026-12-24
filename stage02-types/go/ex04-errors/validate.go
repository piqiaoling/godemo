package validate

import (
	"errors"
	"fmt"
	"strings"
)

var ErrEmpty = errors.New("字段不能为空")

type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Msg)
}

type User struct {
	Name  string
	Email string
	Age   int
}

// Validate 收集所有字段错误，用 errors.Join 合并后返回。
func Validate(u User) error {
	var errs []error
	if strings.TrimSpace(u.Name) == "" {
		errs = append(errs, errors.Join(
			&ValidationError{Field: "Name", Msg: ErrEmpty.Error()},
			ErrEmpty,
		))
	}
	if !strings.Contains(u.Email, "@") {
		errs = append(errs, &ValidationError{Field: "Email", Msg: "邮箱格式不正确"})
	}
	if u.Age < 0 || u.Age > 150 {
		errs = append(errs, &ValidationError{Field: "Age", Msg: "年龄超出范围"})
	}
	return errors.Join(errs...)
}

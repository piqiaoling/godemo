package config

import (
	"errors"
	"fmt"
	"strings"
)

// ParseError 表示配置文件中某一行格式非法。
type ParseError struct {
	Line int
	Text string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("第 %d 行非法: %q", e.Line, e.Text)
}

// Parse 解析 "key = value" 形式的配置文本，跳过空行与 # 注释。
func Parse(text string) (map[string]string, error) {
	result := make(map[string]string)
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, &ParseError{Line: i + 1, Text: line}
		}
		result[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return result, nil
}

// LineOf 方便调用方通过 errors.AsType 取出解析错误所在的行号。
func LineOf(err error) (int, bool) {
	pe, ok := errors.AsType[*ParseError](err)
	if !ok {
		return 0, false
	}
	return pe.Line, true
}

package stringsx

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// CountRunes 返回字符串中的 Unicode 码点数量。
func CountRunes(s string) int {
	return utf8.RuneCountInString(s)
}

var placeholder = regexp.MustCompile(`\{\{\s*\.([A-Za-z_][A-Za-z0-9_]*)\s*\}\}`)

// Render 把 "Hi {{.Name}}" 形式的模板中的占位符替换为 data 中同名的值。
func Render(tmpl string, data map[string]string) string {
	var b strings.Builder
	b.Grow(len(tmpl))
	last := 0
	for _, loc := range placeholder.FindAllStringSubmatchIndex(tmpl, -1) {
		b.WriteString(tmpl[last:loc[0]])
		key := tmpl[loc[2]:loc[3]]
		b.WriteString(data[key])
		last = loc[1]
	}
	b.WriteString(tmpl[last:])
	return b.String()
}

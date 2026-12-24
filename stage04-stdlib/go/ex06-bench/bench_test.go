package bench

import (
	"strings"
	"testing"
)

var sink string

func joinLoop(parts []string) string {
	var s string
	for _, p := range parts {
		s += p
	}
	return s
}

func joinBuilder(parts []string) string {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(p)
	}
	return b.String()
}

func sample() []string {
	parts := make([]string, 100)
	for i := range parts {
		parts[i] = "hello"
	}
	return parts
}

// 运行: go test -bench=. -benchmem ./stage04-stdlib/go/ex06-bench
func BenchmarkJoinLoop(b *testing.B) {
	parts := sample()
	for b.Loop() {
		sink = joinLoop(parts)
	}
}

func BenchmarkJoinBuilder(b *testing.B) {
	parts := sample()
	for b.Loop() {
		sink = joinBuilder(parts)
	}
}

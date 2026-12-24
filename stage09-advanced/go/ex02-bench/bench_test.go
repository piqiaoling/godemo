package bench

import (
	"strings"
	"testing"
)

var sink string

// ConcatLoop 每次 += 都分配新字符串，总分配量与片段数成正比。
func ConcatLoop(parts []string) string {
	var s string
	for _, p := range parts {
		s += p
	}
	return s
}

// ConcatBuilder 用 strings.Builder 预分配容量，几乎只分配一次。
func ConcatBuilder(parts []string) string {
	total := 0
	for _, p := range parts {
		total += len(p)
	}
	var b strings.Builder
	b.Grow(total)
	for _, p := range parts {
		b.WriteString(p)
	}
	return b.String()
}

func sampleParts() []string {
	parts := make([]string, 100)
	for i := range parts {
		parts[i] = "hello"
	}
	return parts
}

// 运行: go test -bench=. -benchmem ./stage09-advanced/go/ex02-bench
// 对比: go test -bench=. -benchmem -count=10 ./stage09-advanced/go/ex02-bench > old.txt
// 再用 benchstat 对比两份结果: go run golang.org/x/perf/cmd/benchstat@latest old.txt new.txt
func BenchmarkConcatLoop(b *testing.B) {
	parts := sampleParts()
	b.ReportAllocs()
	for b.Loop() {
		sink = ConcatLoop(parts)
	}
}

func BenchmarkConcatBuilder(b *testing.B) {
	parts := sampleParts()
	b.ReportAllocs()
	for b.Loop() {
		sink = ConcatBuilder(parts)
	}
}

func TestEquivalent(t *testing.T) {
	parts := sampleParts()
	if ConcatLoop(parts) != ConcatBuilder(parts) {
		t.Fatal("两种实现结果必须一致")
	}
}

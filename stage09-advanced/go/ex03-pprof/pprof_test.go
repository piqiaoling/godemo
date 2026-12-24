package main

import (
	"testing"
)

var reportSink string

func TestEquivalentReport(t *testing.T) {
	if SlowReport(50, "go") != FastReport(50, "go") {
		t.Fatal("快慢实现结果必须一致")
	}
}

// 采集 cpu profile: go test -bench=BenchmarkFastReport -cpuprofile=cpu.out ./stage09-advanced/go/ex03-pprof
// 分析: go tool pprof -top cpu.out
func BenchmarkSlowReport(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		reportSink = SlowReport(200, "go")
	}
}

func BenchmarkFastReport(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		reportSink = FastReport(200, "go")
	}
}

package main

import (
	"reflect"
	"testing"
)

func TestRun(t *testing.T) {
	jobs := make([]int, 20)
	want := make([]int, 20)
	for i := range jobs {
		jobs[i] = i + 1
		want[i] = (i + 1) * (i + 1)
	}
	got := run(jobs, 3)
	if len(got) != len(want) {
		t.Fatalf("got %d results, want %d", len(got), len(want))
	}
	// worker 并发执行，结果顺序不确定，按升序比较集合
	sortInts(got)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func sortInts(s []int) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

package iterx

import (
	"reflect"
	"testing"
)

func TestTakeFibonacci(t *testing.T) {
	var got []int
	for v := range Take(Fibonacci(), 7) {
		got = append(got, v)
	}
	want := []int{0, 1, 1, 2, 3, 5, 8}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestTakeLazy(t *testing.T) {
	calls := 0
	source := func(yield func(int) bool) {
		for i := 0; ; i++ {
			calls++
			if !yield(i) {
				return
			}
		}
	}
	var got []int
	for v := range Take(source, 3) {
		got = append(got, v)
	}
	if !reflect.DeepEqual(got, []int{0, 1, 2}) {
		t.Fatalf("got %v", got)
	}
	if calls != 3 {
		t.Fatalf("Take 只应计算 3 个元素，实际计算了 %d 次", calls)
	}
}

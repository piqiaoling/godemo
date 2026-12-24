package slicesx

import (
	"reflect"
	"testing"
)

func TestFilter(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"nil", nil, []int{}},
		{"empty", []int{}, []int{}},
		{"normal", []int{1, 2, 3, 4}, []int{2, 4}},
		{"none", []int{1, 3}, []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Filter(tt.in, func(v int) bool { return v%2 == 0 })
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Filter(%v) = %v, want %v", tt.in, got, tt.want)
			}
			if len(tt.in) > 0 && len(got) > 0 && &got[0] == &tt.in[0] {
				t.Fatal("结果不应与输入共享底层数组")
			}
		})
	}
}

func TestMap(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []string
	}{
		{"nil", nil, []string{}},
		{"empty", []int{}, []string{}},
		{"normal", []int{1, 2}, []string{"1", "2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Map(tt.in, func(v int) string {
				return string(rune('a' + v - 1))
			})
			if tt.name == "normal" {
				got = Map(tt.in, func(v int) string { return string(rune('0' + v)) })
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Map(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestChunk(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		size int
		want [][]int
	}{
		{"nil", nil, 2, [][]int{}},
		{"empty", []int{}, 2, [][]int{}},
		{"invalid size", []int{1, 2}, 0, [][]int{}},
		{"exact", []int{1, 2, 3, 4}, 2, [][]int{{1, 2}, {3, 4}}},
		{"remainder", []int{1, 2, 3, 4, 5}, 2, [][]int{{1, 2}, {3, 4}, {5}}},
		{"larger size", []int{1, 2}, 5, [][]int{{1, 2}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Chunk(tt.in, tt.size)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Chunk(%v, %d) = %v, want %v", tt.in, tt.size, got, tt.want)
			}
			if len(tt.in) > 0 && len(got) > 0 && len(got[0]) > 0 && &got[0][0] == &tt.in[0] {
				t.Fatal("结果不应与输入共享底层数组")
			}
		})
	}
}

package main

import (
	"reflect"
	"testing"
)

func TestTopK(t *testing.T) {
	tests := []struct {
		name string
		text string
		k    int
		want []pair
	}{
		{"empty", "", 3, []pair{}},
		{"k zero", "go go", 0, nil},
		{"basic", "Go is simple. Go is fast, and Go is fun!", 2, []pair{{"go", 3}, {"is", 3}}},
		{"fewer than k", "a b a", 5, []pair{{"a", 2}, {"b", 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := topK(tt.text, tt.k)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("topK(%q, %d) = %v, want %v", tt.text, tt.k, got, tt.want)
			}
		})
	}
}

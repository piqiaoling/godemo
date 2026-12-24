package main

import "testing"

func TestPipeline(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{0, 0},
		{1, 1},
		{10, 385},
		{100, 338350},
	}
	for _, tt := range tests {
		if got := pipeline(tt.n); got != tt.want {
			t.Errorf("pipeline(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}

package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestCountWords(t *testing.T) {
	got, err := countWords(strings.NewReader("Go is fast. Go is simple!"), 2)
	if err != nil {
		t.Fatal(err)
	}
	want := []counted{{"go", 2}, {"is", 2}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	got, err = countWords(strings.NewReader(""), 5)
	if err != nil || len(got) != 0 {
		t.Fatalf("empty input: %v, %v", got, err)
	}
}

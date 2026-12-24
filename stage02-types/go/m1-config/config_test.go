package config

import (
	"errors"
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    map[string]string
		wantErr bool
	}{
		{
			name:  "normal",
			input: "# 注释\nname = godemo\nport=8080\nempty =\n",
			want:  map[string]string{"name": "godemo", "port": "8080", "empty": ""},
		},
		{"empty", "", map[string]string{}, false},
		{"comments only", "# a\n  # b\n", map[string]string{}, false},
		{"invalid line", "name = godemo\nbad line\n", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Parse() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Parse() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseErrorLine(t *testing.T) {
	_, err := Parse("# 注释\nname = godemo\nbad line\n")
	pe, ok := errors.AsType[*ParseError](err)
	if !ok || pe.Line != 3 {
		t.Fatalf("期望第 3 行 ParseError，得到 %v, %v", pe, ok)
	}
	if line, ok := LineOf(err); !ok || line != 3 {
		t.Fatalf("LineOf = %d, %v", line, ok)
	}
}

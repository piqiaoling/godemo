package stringsx

import "testing"

func TestCountRunes(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"中文", 2},
		{"Hello", 5},
		{"Go语言", 4},
	}
	for _, tt := range tests {
		if got := CountRunes(tt.in); got != tt.want {
			t.Errorf("CountRunes(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestRender(t *testing.T) {
	tests := []struct {
		tmpl string
		data map[string]string
		want string
	}{
		{"Hi {{.Name}}", map[string]string{"Name": "Go"}, "Hi Go"},
		{"{{ .A }}/{{.B}}!", map[string]string{"A": "1", "B": "2"}, "1/2!"},
		{"no placeholder", nil, "no placeholder"},
		{"Hello {{.Missing}}", map[string]string{}, "Hello "},
	}
	for _, tt := range tests {
		if got := Render(tt.tmpl, tt.data); got != tt.want {
			t.Errorf("Render(%q) = %q, want %q", tt.tmpl, got, tt.want)
		}
	}
}

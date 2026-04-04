package stringutil

import "testing"

func TestIsEmpty(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{name: "empty string", s: "", want: true},
		{name: "whitespace only", s: "   ", want: true},
		{name: "tab only", s: "\t", want: true},
		{name: "newline only", s: "\n", want: true},
		{name: "non-empty string", s: "hello", want: false},
		{name: "string with surrounding whitespace", s: "  hello  ", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsEmpty(tt.s); got != tt.want {
				t.Errorf("IsEmpty(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}

func TestIsNotEmpty(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{name: "empty string", s: "", want: false},
		{name: "whitespace only", s: "   ", want: false},
		{name: "non-empty string", s: "hello", want: true},
		{name: "string with surrounding whitespace", s: "  hello  ", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsNotEmpty(tt.s); got != tt.want {
				t.Errorf("IsNotEmpty(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}

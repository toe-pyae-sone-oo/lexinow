package jsonutil

import (
	"strings"
	"testing"
)

func TestSafeMarshal(t *testing.T) {
	tests := []struct {
		name       string
		input      any
		wantResult string
		wantPrefix string
	}{
		{
			name:       "nil returns 'nil'",
			input:      nil,
			wantResult: "nil",
		},
		{
			name:       "string value",
			input:      "hello",
			wantResult: `"hello"`,
		},
		{
			name:       "integer value",
			input:      42,
			wantResult: "42",
		},
		{
			name:       "boolean true",
			input:      true,
			wantResult: "true",
		},
		{
			name:       "simple struct",
			input:      struct{ Name string }{Name: "test"},
			wantResult: `{"Name":"test"}`,
		},
		{
			name:       "map",
			input:      map[string]int{"a": 1},
			wantResult: `{"a":1}`,
		},
		{
			name:        "unmarshalable value returns error string",
			input:       make(chan int),
			wantPrefix:  "failed to marshal:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SafeMarshal(tt.input)
			if tt.wantPrefix != "" {
				if !strings.HasPrefix(got, tt.wantPrefix) {
					t.Errorf("SafeMarshal() = %q, want prefix %q", got, tt.wantPrefix)
				}
				return
			}
			if got != tt.wantResult {
				t.Errorf("SafeMarshal() = %q, want %q", got, tt.wantResult)
			}
		})
	}
}

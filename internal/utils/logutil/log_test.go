package logutil

import (
	"strings"
	"testing"
)

func TestTruncate(t *testing.T) {
	tests := []struct {
		name    string
		msg     string
		wantMsg string
	}{
		{
			name:    "empty string",
			msg:     "",
			wantMsg: "",
		},
		{
			name:    "short string is unchanged",
			msg:     "hello",
			wantMsg: "hello",
		},
		{
			name:    "exactly maxLength is unchanged",
			msg:     strings.Repeat("a", maxLength),
			wantMsg: strings.Repeat("a", maxLength),
		},
		{
			name:    "longer than maxLength is truncated",
			msg:     strings.Repeat("a", maxLength+50),
			wantMsg: strings.Repeat("a", maxLength),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Truncate(tt.msg)
			if got != tt.wantMsg {
				t.Errorf("Truncate() = %q, want %q", got, tt.wantMsg)
			}
		})
	}
}

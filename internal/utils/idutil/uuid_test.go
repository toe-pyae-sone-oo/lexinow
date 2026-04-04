package idutil

import (
	"regexp"
	"testing"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func TestGenerateUUID(t *testing.T) {
	tests := []struct {
		name  string
		count int
	}{
		{name: "generates unique UUIDs with valid format", count: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seen := make(map[string]bool)
			for i := 0; i < tt.count; i++ {
				got := GenerateUUID()
				if !uuidPattern.MatchString(got) {
					t.Errorf("GenerateUUID() = %q, does not match UUID format", got)
				}
				if seen[got] {
					t.Errorf("GenerateUUID() returned duplicate value: %q", got)
				}
				seen[got] = true
			}
		})
	}
}

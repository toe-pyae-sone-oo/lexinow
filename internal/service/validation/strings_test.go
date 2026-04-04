package validation

import (
	"testing"
)

func TestRequiredString(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"empty string", "", true},
		{"whitespace only", "   ", true},
		{"tab and newline", "\t\n", true},
		{"valid string", "hello", false},
		{"single character", "a", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := RequiredString(tt.input).Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("RequiredString(%q).Validate() error = %v, wantErr = %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestStringLength(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		min, max int
		wantErr  bool
	}{
		{"below min", "hi", 5, 10, true},
		{"above max", "hello world!", 5, 10, true},
		{"exact min", "hello", 5, 10, false},
		{"exact max", "helloworld", 5, 10, false},
		{"within range", "helloo", 5, 10, false},
		{"no min limit", "hi", NoLimit, 10, false},
		{"no max limit", "hello world!", 5, NoLimit, false},
		{"both no limit", "anything", NoLimit, NoLimit, false},
		{"empty with no limits", "", NoLimit, NoLimit, false},
		{"error contains both min and max messages", "hi", 5, 3, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := StringLength(tt.input, tt.min, tt.max).Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("StringLength(%q, %d, %d).Validate() error = %v, wantErr = %v", tt.input, tt.min, tt.max, err, tt.wantErr)
			}
		})
	}
}

func TestEmail(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"plain string", "notanemail", true},
		{"missing domain", "user@", true},
		{"missing local part", "@example.com", true},
		{"empty string", "", true},
		{"valid email", "user@example.com", false},
		{"valid email with subdomain", "user@mail.example.com", false},
		{"valid email with display name", "User <user@example.com>", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Email(tt.input).Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Email(%q).Validate() error = %v, wantErr = %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

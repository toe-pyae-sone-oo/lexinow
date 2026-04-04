package validation

import (
	"strings"
	"testing"
)

func TestAnd(t *testing.T) {
	pass := Validator[string]{condition: func() error { return nil }}
	nilValidator := Validator[string]{}
	failRequired := RequiredString("")
	failLength := StringLength("hi", 5, 10)

	tests := []struct {
		name       string
		validators []Validator[string]
		wantErr    bool
		wantMsgSep bool
	}{
		{
			name:       "all validators pass",
			validators: []Validator[string]{pass, pass},
			wantErr:    false,
		},
		{
			name:       "one validator fails",
			validators: []Validator[string]{pass, failRequired},
			wantErr:    true,
		},
		{
			name:       "multiple validators fail and messages are combined",
			validators: []Validator[string]{failRequired, failLength},
			wantErr:    true,
			wantMsgSep: true,
		},
		{
			name:       "empty validator list returns no error",
			validators: []Validator[string]{},
			wantErr:    false,
		},
		{
			name:       "nil condition validator passes",
			validators: []Validator[string]{nilValidator},
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := And(tt.validators...).Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("And().Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
			if tt.wantMsgSep && (err == nil || !strings.Contains(err.Error(), "|")) {
				t.Errorf("expected combined message with separator, got: %q", err)
			}
		})
	}
}

func TestValidatorAnd_Method(t *testing.T) {
	pass := Validator[string]{condition: func() error { return nil }}
	fail := RequiredString("")

	tests := []struct {
		name      string
		base      Validator[string]
		chained   Validator[string]
		wantErr   bool
	}{
		{
			name:    "chained And method passes",
			base:    pass,
			chained: pass,
			wantErr: false,
		},
		{
			name:    "chained And method fails",
			base:    pass,
			chained: fail,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.base.And(tt.chained).Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validator.And().Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

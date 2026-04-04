package service

import (
	"context"
	"errors"
	"lexinow/internal/dto"
	"lexinow/internal/errz"
	"testing"
)

func TestCreateAccountRequest_Validate(t *testing.T) {
	tests := []struct {
		name            string
		username        string
		email           string
		wantErr         bool
		wantUsernameErr bool
		wantEmailErr    bool
	}{
		{
			name:     "valid request",
			username: "johnsmith",
			email:    "john@example.com",
			wantErr:  false,
		},
		{
			name:            "empty username",
			username:        "",
			email:           "john@example.com",
			wantErr:         true,
			wantUsernameErr: true,
		},
		{
			name:            "username too short",
			username:        "john",
			email:           "john@example.com",
			wantErr:         true,
			wantUsernameErr: true,
		},
		{
			name:            "username too long",
			username:        "johnsmithwithalongname",
			email:           "john@example.com",
			wantErr:         true,
			wantUsernameErr: true,
		},
		{
			name:         "empty email",
			username:     "johnsmith",
			email:        "",
			wantErr:      true,
			wantEmailErr: true,
		},
		{
			name:         "invalid email",
			username:     "johnsmith",
			email:        "notanemail",
			wantErr:      true,
			wantEmailErr: true,
		},
		{
			name:            "both username and email invalid",
			username:        "jo",
			email:           "bad",
			wantErr:         true,
			wantUsernameErr: true,
			wantEmailErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &CreateAccountRequest{Username: tt.username, Email: tt.email}
			err := req.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
			if !tt.wantErr {
				return
			}
			var ezErr *errz.Error
			if !errors.As(err, &ezErr) {
				t.Fatalf("expected *errz.Error, got %T", err)
			}
			if ezErr.Code() != errz.PARAM {
				t.Errorf("expected PARAM code, got %v", ezErr.Code())
			}
			if _, ok := ezErr.Details()["username"]; tt.wantUsernameErr && !ok {
				t.Errorf("expected 'username' in error details, got %v", ezErr.Details())
			}
			if _, ok := ezErr.Details()["email"]; tt.wantEmailErr && !ok {
				t.Errorf("expected 'email' in error details, got %v", ezErr.Details())
			}
		})
	}
}

func TestHandler_CreateAccount(t *testing.T) {
	ctx := context.Background()
	modErr := errors.New("module error")

	tests := []struct {
		name         string
		accountMock  *mockAccountModule
		req          *CreateAccountRequest
		wantErr      bool
		wantParamErr bool
		wantId       string
		wantUsername string
		wantEmail    string
	}{
		{
			name:         "validation error is returned before calling module",
			accountMock:  &mockAccountModule{},
			req:          &CreateAccountRequest{Username: "jo", Email: "bad"},
			wantErr:      true,
			wantParamErr: true,
		},
		{
			name:        "module error is propagated",
			accountMock: &mockAccountModule{err: modErr},
			req:         &CreateAccountRequest{Username: "johnsmith", Email: "john@example.com"},
			wantErr:     true,
		},
		{
			name:         "returns created account response",
			accountMock:  &mockAccountModule{account: &dto.Account{Id: "uuid-123", Username: "johnsmith", Email: "john@example.com"}},
			req:          &CreateAccountRequest{Username: "johnsmith", Email: "john@example.com"},
			wantId:       "uuid-123",
			wantUsername: "johnsmith",
			wantEmail:    "john@example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(&mockDictModule{}, tt.accountMock)
			resp, err := h.CreateAccount(ctx, tt.req)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.wantParamErr {
					var ezErr *errz.Error
					if !errors.As(err, &ezErr) || ezErr.Code() != errz.PARAM {
						t.Errorf("expected PARAM errz error, got %v", err)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.Id != tt.wantId || resp.Username != tt.wantUsername || resp.Email != tt.wantEmail {
				t.Errorf("unexpected response: got id=%q username=%q email=%q", resp.Id, resp.Username, resp.Email)
			}
		})
	}
}

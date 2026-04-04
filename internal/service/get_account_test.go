package service

import (
	"context"
	"errors"
	"lexinow/internal/dto"
	"testing"
)

func TestHandler_GetAccount(t *testing.T) {
	ctx := context.Background()
	modErr := errors.New("not found")

	tests := []struct {
		name         string
		accountMock  *mockAccountModule
		req          *GetAccountRequest
		wantErr      error
		wantId       string
		wantUsername string
		wantEmail    string
	}{
		{
			name:        "module error is propagated",
			accountMock: &mockAccountModule{err: modErr},
			req:         &GetAccountRequest{Id: "some-id"},
			wantErr:     modErr,
		},
		{
			name:         "returns account response",
			accountMock:  &mockAccountModule{account: &dto.Account{Id: "uuid-123", Username: "johnsmith", Email: "john@example.com"}},
			req:          &GetAccountRequest{Id: "uuid-123"},
			wantId:       "uuid-123",
			wantUsername: "johnsmith",
			wantEmail:    "john@example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(&mockDictModule{}, tt.accountMock)
			resp, err := h.GetAccount(ctx, tt.req)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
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

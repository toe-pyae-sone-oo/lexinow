package account

import (
	"context"
	"errors"
	"lexinow/internal/dataaccess/db/models"
	"lexinow/internal/dto"
	"testing"
)

type mockAccDM struct {
	account   *models.Account
	createErr error
	getErr    error
}

func (m *mockAccDM) Create(_ context.Context, account *models.Account) error {
	if m.createErr != nil {
		return m.createErr
	}
	account.ExternalId = "generated-uuid"
	return nil
}

func (m *mockAccDM) GetByExternalId(_ context.Context, _ string) (*models.Account, error) {
	return m.account, m.getErr
}

// capturingAccDM captures the account passed to Create for inspection.
type capturingAccDM struct {
	created *models.Account
}

func (c *capturingAccDM) Create(_ context.Context, account *models.Account) error {
	c.created = account
	account.ExternalId = "generated-uuid"
	return nil
}

func (c *capturingAccDM) GetByExternalId(_ context.Context, _ string) (*models.Account, error) {
	return nil, nil
}

func TestCreateAccount(t *testing.T) {
	ctx := context.Background()
	dmErr := errors.New("db error")

	tests := []struct {
		name         string
		dm           AccDM
		input        *dto.Account
		wantErr      error
		wantId       string
		wantUsername string
		wantEmail    string
		verify       func(t *testing.T, dm AccDM)
	}{
		{
			name:    "DM error is propagated",
			dm:      &mockAccDM{createErr: dmErr},
			input:   &dto.Account{Username: "john", Email: "john@example.com"},
			wantErr: dmErr,
		},
		{
			name:         "returns account DTO with generated UUID",
			dm:           &mockAccDM{},
			input:        &dto.Account{Username: "john", Email: "john@example.com"},
			wantId:       "generated-uuid",
			wantUsername: "john",
			wantEmail:    "john@example.com",
		},
		{
			name:  "passes username and email to DM",
			dm:    &capturingAccDM{},
			input: &dto.Account{Username: "jane", Email: "jane@example.com"},
			verify: func(t *testing.T, dm AccDM) {
				cap := dm.(*capturingAccDM)
				if cap.created.Username != "jane" || cap.created.Email != "jane@example.com" {
					t.Errorf("unexpected account passed to DM: %+v", cap.created)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mod := New(tt.dm)
			result, err := mod.CreateAccount(ctx, tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.verify != nil {
				tt.verify(t, tt.dm)
				return
			}
			if result.Id != tt.wantId || result.Username != tt.wantUsername || result.Email != tt.wantEmail {
				t.Errorf("unexpected result: got id=%q username=%q email=%q", result.Id, result.Username, result.Email)
			}
		})
	}
}

func TestGetAccountByExternalId(t *testing.T) {
	ctx := context.Background()
	dmErr := errors.New("not found")

	tests := []struct {
		name         string
		dm           *mockAccDM
		externalId   string
		wantErr      error
		wantId       string
		wantUsername string
		wantEmail    string
	}{
		{
			name:       "DM error is propagated",
			dm:         &mockAccDM{getErr: dmErr},
			externalId: "some-id",
			wantErr:    dmErr,
		},
		{
			name: "returns mapped account DTO",
			dm: &mockAccDM{account: &models.Account{
				ExternalId: "test-uuid",
				Username:   "john",
				Email:      "john@example.com",
			}},
			externalId:   "test-uuid",
			wantId:       "test-uuid",
			wantUsername: "john",
			wantEmail:    "john@example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mod := New(tt.dm)
			result, err := mod.GetAccountByExternalId(ctx, tt.externalId)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Id != tt.wantId || result.Username != tt.wantUsername || result.Email != tt.wantEmail {
				t.Errorf("unexpected result: got id=%q username=%q email=%q", result.Id, result.Username, result.Email)
			}
		})
	}
}

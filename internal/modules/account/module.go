package account

import (
	"context"
	"lexinow/internal/dataaccess/db/models"
	"lexinow/internal/dto"
)

type AccDM interface {
	Create(ctx context.Context, account *models.Account) error
}

type Module struct {
	accountDM AccDM
}

func New(accountDM AccDM) *Module {
	return &Module{
		accountDM: accountDM,
	}
}

func (m *Module) CreateAccount(ctx context.Context, account *dto.Account) (*dto.CreatedAccountInfo, error) {
	newAccount := &models.Account{
		Username: account.Username,
		Email:    account.Email,
	}
	if err := m.accountDM.Create(ctx, newAccount); err != nil {
		return nil, err
	}

	return dto.NewCreatedAccountInfoFromModel(newAccount), nil
}

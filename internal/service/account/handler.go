package account

import (
	"context"
	"lexinow/internal/dto"
)

type AccModule interface {
	CreateAccount(ctx context.Context, account *dto.Account) (*dto.Account, error)
	GetAccountByExternalId(ctx context.Context, externalId string) (*dto.Account, error)
}

type Handler struct {
	accountModule AccModule
}

func NewHandler(accountModule AccModule) *Handler {
	return &Handler{
		accountModule: accountModule,
	}
}

package account

import (
	"context"
	"lexinow/internal/dto"
)

type AccModule interface {
	CreateAccount(ctx context.Context, account *dto.Account) (*dto.CreatedAccountInfo, error)
}

type Handler struct {
	accountModule AccModule
}

func NewHandler(accountModule AccModule) *Handler {
	return &Handler{
		accountModule: accountModule,
	}
}

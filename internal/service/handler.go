package service

import (
	"context"
	"lexinow/internal/dto"
)

type DictModule interface {
	GetWordDefinitions(ctx context.Context, word string) ([]*dto.WordDefinition, error)
	SearchWordsByPrefix(ctx context.Context, prefix string, limit int) ([]string, error)
}

type AccountModule interface {
	CreateAccount(ctx context.Context, account *dto.Account) (*dto.Account, error)
	GetAccountByExternalId(ctx context.Context, externalId string) (*dto.Account, error)
}

type Handler struct {
	dictModule    DictModule
	accountModule AccountModule
}

func NewHandler(dictModule DictModule, accountModule AccountModule) *Handler {
	return &Handler{
		dictModule:    dictModule,
		accountModule: accountModule,
	}
}

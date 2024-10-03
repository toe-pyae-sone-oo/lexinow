package dictionary

import (
	"context"
	"lexinow/internal/dto"
)

type DictModule interface {
	GetWordDefinitions(ctx context.Context, word string) ([]*dto.WordDefinition, error)
	SearchWordsByPrefix(ctx context.Context, prefix string, limit int) ([]string, error)
}

type Handler struct {
	dictModule DictModule
}

func NewHandler(dictModule DictModule) *Handler {
	return &Handler{
		dictModule: dictModule,
	}
}

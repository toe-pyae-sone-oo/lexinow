package dictionary

import (
	"context"
	"lexinow/internal/dataaccess/db/models"
	"lexinow/internal/dto"
	"lexinow/internal/utils/sliceutil"
)

type WordDefinitionDM interface {
	GetByWord(ctx context.Context, word string) ([]*models.WordDefinition, error)
}

type Module struct {
	wordDefinitionDM WordDefinitionDM
}

func New(
	wordDefinitionDM WordDefinitionDM,
) *Module {
	return &Module{
		wordDefinitionDM: wordDefinitionDM,
	}
}

func (m *Module) GetWordDefinitions(ctx context.Context, word string) ([]*dto.WordDefinition, error) {
	wordDefinitions, err := m.wordDefinitionDM.GetByWord(ctx, word)
	if err != nil {
		return nil, err
	}

	return sliceutil.Map(wordDefinitions, dto.NewWordDefinitionFromModel), nil
}

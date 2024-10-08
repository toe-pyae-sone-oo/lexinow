package dictionary

import (
	"context"
	"lexinow/internal/dataaccess/db/models"
	"lexinow/internal/dto"
	"lexinow/internal/utils/sliceutil"
	"strings"
)

type WordDefinitionDM interface {
	GetByWord(ctx context.Context, word string) ([]*models.WordDefinition, error)
}

type WordPrefixIndexDM interface {
	GetWordsByPrefix(ctx context.Context, prefix string, limit int) ([]*models.WordPrefixIndex, error)
}

type Module struct {
	wordDefinitionDM  WordDefinitionDM
	wordPrefixIndexDM WordPrefixIndexDM
}

func New(wordDefinitionDM WordDefinitionDM, wordPrefixIndexDM WordPrefixIndexDM) *Module {
	return &Module{
		wordDefinitionDM:  wordDefinitionDM,
		wordPrefixIndexDM: wordPrefixIndexDM,
	}
}

func (m *Module) GetWordDefinitions(ctx context.Context, word string) ([]*dto.WordDefinition, error) {
	if strings.TrimSpace(word) == "" {
		return nil, nil
	}

	wordDefinitions, err := m.wordDefinitionDM.GetByWord(ctx, word)
	if err != nil {
		return nil, err
	}

	return sliceutil.Map(wordDefinitions, dto.NewWordDefinitionFromModel), nil
}

func (m *Module) SearchWordsByPrefix(ctx context.Context, prefix string, limit int) ([]string, error) {
	if strings.TrimSpace(prefix) == "" {
		return nil, nil
	}

	wordPrefixIndexes, err := m.wordPrefixIndexDM.GetWordsByPrefix(ctx, prefix, limit)
	if err != nil {
		return nil, err
	}

	words := sliceutil.Map(wordPrefixIndexes, func(src *models.WordPrefixIndex) string {
		return src.Word
	})

	return sliceutil.FilterDuplicates(words), nil
}

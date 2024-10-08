package dm

import (
	"context"
	"lexinow/internal/dataaccess/db"
	"lexinow/internal/dataaccess/db/models"
)

type WordDefinition struct {
	db *db.Dictionary
}

func NewWordDefinition(db *db.Dictionary) *WordDefinition {
	return &WordDefinition{db: db}
}

func (d WordDefinition) Insert(ctx context.Context, wordDefinition *models.WordDefinition) error {
	result := d.db.WithContext(ctx).Create(wordDefinition)
	return result.Error
}

func (d WordDefinition) GetById(ctx context.Context, id uint64) (*models.WordDefinition, error) {
	wordDefinition := &models.WordDefinition{Id: id}
	result := d.db.WithContext(ctx).First(wordDefinition)
	if err := result.Error; err != nil {
		return nil, err
	}

	return wordDefinition, nil
}

func (d WordDefinition) GetByWord(ctx context.Context, word string) ([]*models.WordDefinition, error) {
	wordDefinitions := make([]*models.WordDefinition, 0)
	result := d.db.WithContext(ctx).
		Where("word = ?", word).
		Find(&wordDefinitions)
	if err := result.Error; err != nil {
		return nil, err
	}

	return wordDefinitions, nil
}

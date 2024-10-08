package dm

import (
	"context"
	"lexinow/internal/dataaccess/db"
	"lexinow/internal/dataaccess/db/models"
)

type WordPrefixIndex struct {
	db *db.Dictionary
}

func NewWordPrefixIndex(db *db.Dictionary) *WordPrefixIndex {
	return &WordPrefixIndex{
		db: db,
	}
}

func (i WordPrefixIndex) Insert(ctx context.Context, wordPrefixIdx *models.WordPrefixIndex) error {
	result := i.db.WithContext(ctx).Create(wordPrefixIdx)
	return result.Error
}

func (i WordPrefixIndex) Exists(ctx context.Context, prefix string, word string) (bool, error) {
	result := i.db.WithContext(ctx).
		Where("prefix = ?", prefix).
		Where("word = ?", word).
		Find(new(models.WordPrefixIndex))
	if err := result.Error; err != nil {
		return false, err
	}

	return result.RowsAffected > 0, nil
}

func (i WordPrefixIndex) GetWordsByPrefix(ctx context.Context, prefix string, limit int) ([]*models.WordPrefixIndex, error) {
	prefixes := make([]*models.WordPrefixIndex, 0)
	result := i.db.WithContext(ctx).
		Where("prefix = ?", prefix).
		Order("word asc").
		Limit(limit).
		Find(&prefixes)
	if err := result.Error; err != nil {
		return nil, err
	}

	return prefixes, nil
}

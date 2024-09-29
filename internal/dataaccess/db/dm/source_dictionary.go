package dm

import (
	"context"
	"gorm.io/gorm"
	"lexinow/internal/dataaccess/db/models"
)

type SourceWordDefinition struct {
	db *gorm.DB
}

func NewSourceWordDefinition(db *gorm.DB) *SourceWordDefinition {
	return &SourceWordDefinition{db: db}
}

func (d SourceWordDefinition) GetWithCursor(
	ctx context.Context,
	nextCursor *uint64,
	limit int,
) ([]*models.SourceWordDefinition, *uint64, error) {
	sources := make([]*models.SourceWordDefinition, 0)
	extraLimit := limit + 1 // add one more to check if there is more.

	cursor := uint64(0)
	if nextCursor != nil {
		cursor = *nextCursor
	}

	result := d.db.
		WithContext(ctx).
		Find(&sources, "_id > ?", cursor).
		Order("_id asc").
		Limit(extraLimit)
	if err := result.Error; err != nil {
		return nil, nil, err
	}

	if hasMore := len(sources) == extraLimit; hasMore {
		return sources[:limit], &sources[limit].Id, nil
	}

	return sources, nil, nil
}

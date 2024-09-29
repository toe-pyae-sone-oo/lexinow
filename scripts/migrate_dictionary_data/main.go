package main

import (
	"context"
	"errors"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"lexinow/internal/dataaccess/db"
	"lexinow/internal/dataaccess/db/dm"
	"lexinow/internal/dataaccess/db/models"
)

const (
	defaultQueryLimit = 100
)

var (
	sourceDM *dm.SourceWordDefinition
	destDM   *dm.WordDefinition
)

func init() {
	sourceDB, err := gorm.Open(sqlite.Open("resources/db/english_to_burmese_dict.db"), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	destDB, err := db.ConnectDB(db.DatabaseConfig{
		Username:     "root",
		Password:     "",
		Host:         "localhost",
		Port:         "3306",
		DatabaseName: "dictionary_db",
	})
	if err != nil {
		panic(err)
	}

	sourceDM = dm.NewSourceWordDefinition(sourceDB)
	destDM = dm.NewWordDefinition(destDB)
}

func main() {
	var cursor *uint64
	for {
		ctx := context.Background()
		sourceWordDefs, nextCursor, err := sourceDM.GetWithCursor(ctx, cursor, defaultQueryLimit)
		if err != nil {
			panic(err)
		}

		for _, sourceWordDef := range sourceWordDefs {
			_, err := destDM.GetByWord(ctx, sourceWordDef.Word)
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if err := destDM.Insert(ctx, &models.WordDefinition{
					Word:       sourceWordDef.Word,
					Title:      sourceWordDef.Title,
					Definition: sourceWordDef.Definition,
					Synonyms:   sourceWordDef.Synonyms(),
				}); err != nil {
					panic(err)
				}
			}
		}

		if hasMore := nextCursor != nil; !hasMore {
			break
		}
	}
}

package main

import (
	"context"
	"fmt"
	"lexinow/internal/dataaccess/db/models"
	"lexinow/scripts/utils"
)

const (
	defaultQueryLimit = 100
)

func main() {
	sourceDM, err := utils.GetSourceDM()
	if err != nil {
		panic(err)
	}

	wordPrefixDM, err := utils.GetWordPrefixIndexDM()
	if err != nil {
		panic(err)
	}

	var cursor *uint64
	for {
		ctx := context.Background()
		sourceWords, nextCursor, err := sourceDM.GetWithCursor(ctx, cursor, defaultQueryLimit)
		if err != nil {
			panic(err)
		}

		for _, sourceWord := range sourceWords {
			for _, wordPrefix := range sourceWord.GenerateWordPrefixes() {
				exists, err := wordPrefixDM.Exists(ctx, wordPrefix, sourceWord.Word)
				if err != nil {
					panic(err)
				}

				if exists {
					continue
				}

				if err := wordPrefixDM.Insert(ctx, &models.WordPrefixIndex{
					Prefix: wordPrefix,
					Word:   sourceWord.Word,
				}); err != nil {
					fmt.Printf("unable to insert prefix=%s, word=%s\n", wordPrefix, sourceWord.Word)
				}
			}
		}

		if hasMore := nextCursor != nil; !hasMore {
			break
		}
	}
}

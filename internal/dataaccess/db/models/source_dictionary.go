package models

import (
	"lexinow/internal/dataaccess/db/types"
	"strings"
)

type SourceWordDefinition struct {
	Id         uint64 `gorm:"column:_id"`
	Word       string `gorm:"column:stripword"`
	Title      string `gorm:"column:title"`
	Definition string `gorm:"column:definition"`
	Synonym    string `gorm:"column:synonym"`
}

func (d SourceWordDefinition) TableName() string {
	return TblNameSourceDictionary
}

func (d SourceWordDefinition) Synonyms() types.StringArray {
	synonyms := make([]string, 0)
	for _, synonym := range strings.Split(d.Synonym, ",") {
		synonym = strings.TrimSpace(synonym)
		synonyms = append(synonyms, synonym)
	}
	return synonyms
}

func (d SourceWordDefinition) GenerateWordPrefixes() []string {
	var prefixes []string
	for i := 1; i <= len(d.Word); i++ {
		prefixes = append(prefixes, d.Word[:i])
	}
	return prefixes
}

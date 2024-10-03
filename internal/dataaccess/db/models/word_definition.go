package models

import (
	"lexinow/internal/dataaccess/db/types"
)

type WordDefinition struct {
	Id         uint64 `gorm:"primaryKey"`
	Word       string
	Title      string
	Definition string
	Synonyms   types.StringArray `gorm:"type:TEXT"`
	CreatedAt  int64             `gorm:"autoCreateTime"`
	UpdatedAt  int64             `gorm:"autoUpdateTime"`
}

func (d WordDefinition) TableName() string {
	return TblWordDefinition
}

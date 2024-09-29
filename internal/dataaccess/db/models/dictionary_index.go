package models

type DictionaryIndex struct {
	Id        uint64 `gorm:"primaryKey"`
	IndexWord string
	Word      string
	CreatedAt int64 `gorm:"autoCreateTime"`
	UpdatedAt int64 `gorm:"autoUpdateTime"`
}

func (i DictionaryIndex) TableName() string {
	return TblNameDictionaryIndex
}

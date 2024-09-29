package models

type WordPrefixIndex struct {
	Id        uint64 `gorm:"primaryKey"`
	Prefix    string
	Word      string
	CreatedAt int64 `gorm:"autoCreateTime"`
	UpdatedAt int64 `gorm:"autoUpdateTime"`
}

func (i WordPrefixIndex) TableName() string {
	return TblNameWordPrefixIndex
}

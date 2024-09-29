package models

type WordSynonym struct {
	Id        uint64 `gorm:"primaryKey"`
	Word      string
	Synonym   string
	CreatedAt int64 `gorm:"autoCreateTime"`
	UpdatedAt int64 `gorm:"autoUpdateTime"`
}

func (s WordSynonym) TableName() string {
	return TblNameWordSynonym
}

package models

type Dictionary struct {
	Id         uint64 `gorm:"primaryKey"`
	Word       string
	Title      string
	Definition string
	CreatedAt  int64 `gorm:"autoCreateTime"`
	UpdatedAt  int64 `gorm:"autoUpdateTime"`
}

func (d Dictionary) TableName() string {
	return TblNameDictionary
}

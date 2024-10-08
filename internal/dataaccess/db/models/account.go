package models

type Account struct {
	Id         uint64 `gorm:"primaryKey"`
	ExternalId string `gorm:"column:external_id"`
	Username   string
	Email      string
	CreatedAt  int64 `gorm:"autoCreateTime"`
	UpdatedAt  int64 `gorm:"autoUpdateTime"`
}

func (d Account) TableName() string {
	return TblNameAccount
}

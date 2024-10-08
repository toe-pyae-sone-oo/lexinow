package db

import "gorm.io/gorm"

type Dictionary struct {
	*gorm.DB
}

type Account struct {
	*gorm.DB
}

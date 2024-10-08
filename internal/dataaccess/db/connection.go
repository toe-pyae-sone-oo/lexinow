package db

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func ConnectDB(config Config) (*gorm.DB, error) {
	return gorm.Open(mysql.Open(config.GetDNS()), &gorm.Config{})
}

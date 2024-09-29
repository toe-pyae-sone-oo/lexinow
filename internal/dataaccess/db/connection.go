package db

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

const (
	dbDNSTmpl = "%s:%s@tcp(%s:%s)/%s"
)

type DatabaseConfig struct {
	Username     string
	Password     string
	Host         string
	Port         string
	DatabaseName string
}

func (c DatabaseConfig) GetDNS() string {
	return fmt.Sprintf(
		dbDNSTmpl,
		c.Username,
		c.Password,
		c.Host,
		c.Port,
		c.DatabaseName,
	)
}

func ConnectDB(config DatabaseConfig) (*gorm.DB, error) {
	return gorm.Open(mysql.Open(config.GetDNS()), &gorm.Config{})
}

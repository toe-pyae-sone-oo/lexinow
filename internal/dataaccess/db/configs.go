package db

import "fmt"

const (
	dbDNSTmpl = "%s:%s@tcp(%s:%d)/%s"
)

type Config struct {
	Username     string
	Password     string
	Host         string
	Port         int
	DatabaseName string
}

func (c *Config) GetDNS() string {
	return fmt.Sprintf(
		dbDNSTmpl,
		c.Username,
		c.Password,
		c.Host,
		c.Port,
		c.DatabaseName,
	)
}

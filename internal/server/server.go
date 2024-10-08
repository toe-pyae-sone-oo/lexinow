package server

import (
	"fmt"
	"github.com/gin-gonic/gin"
	accservice "lexinow/internal/service/account"
	dictservice "lexinow/internal/service/dictionary"
)

const (
	serverAddrTmpl = "%s:%d"
)

type Config struct {
	Host string
	Port int
}

func (c *Config) GetServerAddress() string {
	return fmt.Sprintf(serverAddrTmpl, c.Host, c.Port)
}

type Server struct {
	cfg               *Config
	dictionaryHandler *dictservice.Handler
	accountHandler    *accservice.Handler
}

func New(
	cfg *Config,
	dictionaryHandler *dictservice.Handler,
	accountHandler *accservice.Handler,
) *Server {
	return &Server{
		cfg:               cfg,
		dictionaryHandler: dictionaryHandler,
		accountHandler:    accountHandler,
	}
}

func (s *Server) Run() error {
	r := gin.Default()

	v1 := r.Group("/v1")
	{
		word := v1.Group("/words")
		{
			word.GET("/definition", dictservice.GetWordDefinitions(s.dictionaryHandler))
			word.GET("/search", dictservice.SearchWords(s.dictionaryHandler))
		}

		account := v1.Group("/accounts")
		{
			account.POST("/", accservice.CreateAccount(s.accountHandler))
			account.GET("/:id", accservice.GetAccount(s.accountHandler))
		}
	}

	return r.Run(s.cfg.GetServerAddress())
}

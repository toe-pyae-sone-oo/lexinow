package server

import (
	"fmt"
	"github.com/gin-gonic/gin"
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
	cfg     *Config
	handler *dictservice.Handler
}

func New(cfg *Config, handler *dictservice.Handler) *Server {
	return &Server{
		cfg:     cfg,
		handler: handler,
	}
}

func (s *Server) Run() error {
	r := gin.Default()

	v1 := r.Group("/v1")
	{
		word := v1.Group("/word")
		{
			word.GET("/definition", dictservice.GetWordDefinitions(s.handler))
			word.GET("/search", dictservice.SearchWordsByPrefix(s.handler))
		}
	}

	return r.Run(s.cfg.GetServerAddress())
}

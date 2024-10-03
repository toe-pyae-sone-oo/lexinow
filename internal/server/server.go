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
	r.GET("/word-definition", dictservice.GetWordDefinitions(s.handler))
	r.GET("/search", dictservice.SearchWords(s.handler))
	return r.Run(s.cfg.GetServerAddress())
}

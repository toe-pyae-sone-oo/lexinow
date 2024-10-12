package server

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"lexinow/internal/api"
	"lexinow/internal/service"
	"net/http"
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

type handlerFunc func(ctx context.Context, req interface{}, resp interface{}) error

type bindReqFunc func(c *gin.Context, req interface{}) error

type middlewareFunc func(f handlerFunc) handlerFunc

type Server struct {
	cfg         *Config
	handler     *HandlerAdapter
	middlewares []func(f handlerFunc) handlerFunc
}

func New(cfg *Config, handler *HandlerAdapter) *Server {
	return &Server{
		cfg:     cfg,
		handler: handler,
	}
}

func (s *Server) Run() error {
	r := gin.Default()
	s.registerMiddlewares()

	v1 := r.Group("/v1")
	{
		word := v1.Group("/words")
		{
			word.GET("/definition", s.providerHandler(
				s.handler.GetWordDefinitions,
				(*gin.Context).ShouldBindQuery,
				new(service.GetWordDefinitionsRequest),
				new(service.GetWordDefinitionsResponse),
			))

			word.GET("/search", s.providerHandler(
				s.handler.SearchWords,
				(*gin.Context).ShouldBindQuery,
				new(service.SearchWordsRequest),
				new(service.SearchWordsResponse),
			))
		}

		account := v1.Group("/accounts")
		{
			account.POST("/", s.providerHandler(
				s.handler.CreateAccount,
				(*gin.Context).ShouldBindBodyWithJSON,
				new(service.CreateAccountRequest),
				new(service.CreateAccountResponse),
			))

			account.GET("/:id", s.providerHandler(
				s.handler.GetAccount,
				(*gin.Context).ShouldBindUri,
				new(service.GetAccountRequest),
				new(service.GetAccountResponse),
			))
		}
	}

	return r.Run(s.cfg.GetServerAddress())
}

func (s *Server) providerHandler(
	handle handlerFunc,
	bind bindReqFunc,
	req interface{},
	resp interface{},
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := bind(c, req); err != nil {
			c.JSON(http.StatusBadRequest, api.Response{
				Message: err.Error(),
			})
			return
		}

		f := handle
		for _, middleware := range s.middlewares {
			f = middleware(f)
		}

		if err := f(c, req, resp); err != nil {
			errInfo := api.RetrieveErrorInfo(err)
			c.JSON(errInfo.Status, api.Response{
				Message: errInfo.Message,
			})
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

func (s *Server) addMiddleware(middleware middlewareFunc) {
	s.middlewares = append(s.middlewares, middleware)
}

func (s *Server) registerMiddlewares() {}

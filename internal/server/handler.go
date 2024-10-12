package server

import (
	"context"
	"lexinow/internal/service"
)

//go:generate gowrap gen -p lexinow/internal/server -i Handler -t ../../resources/templates/handler_adapter_gen.go.tmpl -o handler_adapter_gen.go -g
type Handler interface {
	CreateAccount(ctx context.Context, req *service.CreateAccountRequest) (*service.CreateAccountResponse, error)
	GetAccount(ctx context.Context, req *service.GetAccountRequest) (*service.GetAccountResponse, error)
	GetWordDefinitions(ctx context.Context, req *service.GetWordDefinitionsRequest) (*service.GetWordDefinitionsResponse, error)
	SearchWords(ctx context.Context, req *service.SearchWordsRequest) (*service.SearchWordsResponse, error)
}

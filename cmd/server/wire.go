//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"lexinow/internal/dataaccess/db/dm"
	accmod "lexinow/internal/modules/account"
	dictmod "lexinow/internal/modules/dictionary"
	"lexinow/internal/server"
	"lexinow/internal/service"
)

func initializeServer() (*server.Server, error) {
	wire.Build(
		// DBs
		provideDictionaryDB,
		provideAccountDB,

		// DMs
		dm.NewWordDefinition,
		dm.NewWordPrefixIndex,
		dm.NewAccount,

		// modules
		wire.Bind(new(dictmod.WordDefinitionDM), new(*dm.WordDefinition)),
		wire.Bind(new(dictmod.WordPrefixIndexDM), new(*dm.WordPrefixIndex)),
		dictmod.New,

		wire.Bind(new(accmod.AccDM), new(*dm.Account)),
		accmod.New,

		// handler
		wire.Bind(new(service.DictModule), new(*dictmod.Module)),
		wire.Bind(new(service.AccountModule), new(*accmod.Module)),
		service.NewHandler,

		// server
		wire.Bind(new(server.Handler), new(*service.Handler)),
		server.NewHandlerAdapter,

		provideServerConfig,
		server.ProvideMiddlewares,
		server.New,
	)
	return &server.Server{}, nil
}

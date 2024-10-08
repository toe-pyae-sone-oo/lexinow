//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"lexinow/internal/dataaccess/db/dm"
	accmod "lexinow/internal/modules/account"
	dictmod "lexinow/internal/modules/dictionary"
	"lexinow/internal/server"
	accservice "lexinow/internal/service/account"
	dictservice "lexinow/internal/service/dictionary"
)

func initializeServer() (*server.Server, error) {
	wire.Build(
		// words
		provideDictionaryDB,
		dm.NewWordDefinition,
		dm.NewWordPrefixIndex,

		wire.Bind(new(dictmod.WordDefinitionDM), new(*dm.WordDefinition)),
		wire.Bind(new(dictmod.WordPrefixIndexDM), new(*dm.WordPrefixIndex)),
		dictmod.New,

		wire.Bind(new(dictservice.DictModule), new(*dictmod.Module)),
		dictservice.NewHandler,

		// accounts
		provideAccountDB,
		dm.NewAccount,

		wire.Bind(new(accmod.AccDM), new(*dm.Account)),
		accmod.New,

		wire.Bind(new(accservice.AccModule), new(*accmod.Module)),
		accservice.NewHandler,

		provideServerConfig,
		server.New,
	)
	return &server.Server{}, nil
}

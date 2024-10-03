//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"lexinow/internal/dataaccess/db"
	"lexinow/internal/dataaccess/db/dm"
	dictmod "lexinow/internal/modules/dictionary"
	"lexinow/internal/server"
	dictservice "lexinow/internal/service/dictionary"
)

func provideDictDBConfig() db.DatabaseConfig {
	return db.DatabaseConfig{
		Username:     "root",
		Password:     "",
		Host:         "localhost",
		Port:         3306,
		DatabaseName: "dictionary_db",
	}
}

func provideServerConfig() *server.Config {
	return &server.Config{
		Host: "localhost",
		Port: 8080,
	}
}

func initializeServer() (*server.Server, error) {
	wire.Build(
		provideDictDBConfig,
		db.ConnectDB,

		dm.NewWordDefinition,
		dm.NewWordPrefixIndex,

		wire.Bind(new(dictmod.WordDefinitionDM), new(*dm.WordDefinition)),
		wire.Bind(new(dictmod.WordPrefixIndexDM), new(*dm.WordPrefixIndex)),
		dictmod.New,

		wire.Bind(new(dictservice.DictModule), new(*dictmod.Module)),
		dictservice.NewHandler,

		provideServerConfig,
		server.New,
	)
	return &server.Server{}, nil
}

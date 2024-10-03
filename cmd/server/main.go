package main

import (
	"lexinow/internal/dataaccess/db"
	"lexinow/internal/dataaccess/db/dm"
	dictmod "lexinow/internal/modules/dictionary"
	"lexinow/internal/server"
	dictservice "lexinow/internal/service/dictionary"
)

func main() {
	database, err := db.ConnectDB(db.DatabaseConfig{
		Username:     "root",
		Password:     "",
		Host:         "localhost",
		Port:         3306,
		DatabaseName: "dictionary_db",
	})
	if err != nil {
		panic(err)
	}

	wordDefinitionDM := dm.NewWordDefinition(database)
	module := dictmod.New(wordDefinitionDM)
	handler := dictservice.NewHandler(module)
	apiServer := server.New(
		&server.Config{
			Host: "localhost",
			Port: 8080,
		},
		handler,
	)
	if err := apiServer.Run(); err != nil {
		panic(err)
	}
}

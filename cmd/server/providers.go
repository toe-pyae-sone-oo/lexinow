package main

import (
	"lexinow/internal/dataaccess/db"
	"lexinow/internal/server"
)

func provideDictionaryDB() (*db.Dictionary, error) {
	config := db.Config{
		Username:     "root",
		Password:     "",
		Host:         "localhost",
		Port:         3306,
		DatabaseName: "dictionary_db",
	}

	connectedDB, err := db.ConnectDB(config)
	if err != nil {
		return nil, err
	}

	return &db.Dictionary{
		DB: connectedDB,
	}, nil
}

func provideAccountDB() (*db.Account, error) {
	config := db.Config{
		Username:     "root",
		Password:     "",
		Host:         "localhost",
		Port:         3306,
		DatabaseName: "account_db",
	}

	accountDB, err := db.ConnectDB(config)
	if err != nil {
		return nil, err
	}

	return &db.Account{
		DB: accountDB,
	}, nil
}

func provideServerConfig() *server.Config {
	return &server.Config{
		Host: "localhost",
		Port: 8080,
	}
}

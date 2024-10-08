package utils

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"lexinow/internal/dataaccess/db"
	"lexinow/internal/dataaccess/db/dm"
)

func GetSourceDM() (*dm.SourceWordDefinition, error) {
	sourceDB, err := gorm.Open(sqlite.Open("resources/db/english_to_burmese_dict.db"), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return dm.NewSourceWordDefinition(sourceDB), nil
}

var (
	destDB *gorm.DB
)

func init() {
	var err error
	if destDB, err = db.ConnectDB(db.Config{
		Username:     "root",
		Password:     "",
		Host:         "localhost",
		Port:         3306,
		DatabaseName: "dictionary_db",
	}); err != nil {
		panic(err)
	}
}

func GetWordDefinitionDM() (*dm.WordDefinition, error) {
	return dm.NewWordDefinition(&db.Dictionary{DB: destDB}), nil
}

func GetWordPrefixIndexDM() (*dm.WordPrefixIndex, error) {
	return dm.NewWordPrefixIndex(&db.Dictionary{DB: destDB}), nil
}

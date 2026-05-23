package object

import (
	"os"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var Database *gorm.DB

func init() {
	os.MkdirAll("data", 0755)
	var err error
	Database, err = gorm.Open(sqlite.Open("data/note.db"), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	if err := Database.AutoMigrate(&Note{}, &Tag{}); err != nil {
		panic(err)
	}
}

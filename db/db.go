package db

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"log"
)

var DB *gorm.DB

func Init() {
	dbPath := "app.db"

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to SQLite:", err)
	}

	DB = db
}

func Migrate() {
	err := DB.AutoMigrate(&Character{}, &Chat{}, &Message{}, &CharacterChat{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
}

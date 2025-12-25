package database

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"procurement-fiber/internal/config"
)

var DB *gorm.DB

func Connect() {
	db, err := gorm.Open(postgres.Open(config.DBDSN()), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	DB = db
	log.Println("database connected")
}

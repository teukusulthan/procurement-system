package database

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"procurement-system/internal/config"
	"procurement-system/internal/models"
)

var DB *gorm.DB

func Connect() {
	db, err := gorm.Open(postgres.Open(config.DBDSN()), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	err = db.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatal("failed to migrate user:", err)
	}

	DB = db
	db.AutoMigrate(
		&models.User{},
		&models.Supplier{},
		&models.Item{},
		&models.Purchasing{},
		&models.PurchasingDetail{},
	)

	log.Println("database connected")
}

package database

import (
	"apk-api/internal/model"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	db, err := gorm.Open(sqlite.Open("apks.db"), &gorm.Config{})

	if err != nil {
		log.Fatal("Erro ao conectar com o banco")
	}

	DB = db

	if err := DB.AutoMigrate(&model.Apk{}); err != nil {
		log.Fatal("Erro no migrate:", err);
	}
}

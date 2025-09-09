package db

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/joho/godotenv"

	"go-gin-api/internal/logger"
	"go-gin-api/internal/models"
)

var DB *gorm.DB

func Init(log logger.Logger) {

	err := godotenv.Load()
	if err != nil {
		log.Error("Error loading .env file", err)
		panic(err)
	}

	dsn := fmt.Sprintf(
		"host=localhost user=%s password=%s dbname=%s port=5432 sslmode=disable",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Error("Ошибка подключения к БД", err)
		panic(err)
	}

	if err := database.AutoMigrate(&models.Subscription{}); err != nil {
		log.Error("Ошибка миграции", err)
		panic(err)
	}

	log.Info("Подключение к БД успешно")
	DB = database
}

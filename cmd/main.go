package main

import (
	"log"

	_ "go-gin-api/docs" // подключаем docs

	"github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"go-gin-api/internal/controllers"
	"go-gin-api/internal/db"
	"go-gin-api/internal/logger"
	"go-gin-api/internal/routes"
	"go-gin-api/internal/services"
)

// @title           Subscription API
// @version         1.0
// @description     CRUDL сервис для управления подписками
// @host            localhost:8080
// @BasePath        /api
func main() {
	// инициализация логгера
	zapLogger, err := logger.NewZapLogger()
	if err != nil {
		log.Fatal("Ошибка инициализации логгера:", err)
	}

	// подключение к БД
	db.Init(zapLogger)

	// DI
	service := services.NewSubscriptionService(zapLogger)
	controller := controllers.NewSubscriptionController(service, zapLogger)
	r := routes.SetupRouter(controller, zapLogger)


	// Swagger UI подключаем здесь
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	zapLogger.Info("Сервис запущен на порту 8080")
	r.Run(":8080")
}

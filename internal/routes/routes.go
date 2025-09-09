package routes

import (
	"github.com/gin-gonic/gin"
	"go-gin-api/internal/controllers"
	"go-gin-api/internal/logger"
)

func SetupRouter(subController *controllers.SubscriptionController, log logger.Logger) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		api.POST("/subscriptions", subController.CreateSubscription)
		api.GET("/subscriptions/:id", subController.GetSubscription)
		api.GET("/subscriptions", subController.ListSubscriptions)
		api.PUT("/subscriptions/:id", subController.UpdateSubscription)
		api.DELETE("/subscriptions/:id", subController.DeleteSubscription)

		api.GET("/subscriptions/total", subController.GetTotalPrice)
	}

	log.Info("Роуты инициализированы")
	return r
}

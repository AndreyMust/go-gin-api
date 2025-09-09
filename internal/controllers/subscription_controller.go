package controllers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go-gin-api/internal/logger"
	"go-gin-api/internal/models"
	"go-gin-api/internal/services"
)

type SubscriptionController struct {
	service *services.SubscriptionService
	log     logger.Logger
}

func NewSubscriptionController(service *services.SubscriptionService, log logger.Logger) *SubscriptionController {
	return &SubscriptionController{service: service, log: log}
}

// CreateSubscription godoc
// @Summary      Создать подписку
// @Description  Создаёт новую подписку в системе
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        subscription  body      models.Subscription  true  "Данные подписки"
// @Success      201  {object}  models.Subscription
// @Router       /subscriptions [post]
func (ctl *SubscriptionController) CreateSubscription(c *gin.Context) {
	var sub models.Subscription
	if err := c.ShouldBindJSON(&sub); err != nil {
		ctl.log.Error("Ошибка биндинга JSON при создании подписки", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctl.log.Info("Запрос на создание подписки", "user_id", sub.UserID, "service", sub.ServiceName)

	if err := ctl.service.CreateSubscription(&sub); err != nil {
		ctl.log.Error("Не удалось создать подписку", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось создать подписку"})
		return
	}
	ctl.log.Info("Подписка успешно создана", "id", sub.ID)
	c.JSON(http.StatusCreated, sub)
}


// GetSubscription godoc
// @Summary      Получить подписку по ID
// @Description  Возвращает данные подписки по её идентификатору
// @Tags         subscriptions
// @Produce      json
// @Param        id   path      int  true  "ID подписки"
// @Success      200  {object}  models.Subscription
// @Router       /subscriptions/{id} [get]
func (ctl *SubscriptionController) GetSubscription(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	ctl.log.Info("Запрос на получение подписки", "id", id)

	sub, err := ctl.service.GetSubscription(uint(id))
	if err != nil {
		ctl.log.Error("Подписка не найдена", err, "id", id)
		c.JSON(http.StatusNotFound, gin.H{"error": "Подписка не найдена"})
		return
	}
	ctl.log.Info("Подписка успешно получена", "id", id)
	c.JSON(http.StatusOK, sub)
}

// ListSubscriptions godoc
// @Summary      Получить список подписок
// @Description  Возвращает все подписки из базы данных
// @Tags         subscriptions
// @Produce      json
// @Success      200  {array}   models.Subscription
// @Router       /subscriptions [get]
func (ctl *SubscriptionController) ListSubscriptions(c *gin.Context) {
	ctl.log.Info("Запрос на получение списка подписок")

	subs, err := ctl.service.ListSubscriptions()
	if err != nil {
		ctl.log.Error("Ошибка получения списка подписок", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения списка"})
		return
	}
	ctl.log.Info("Список подписок успешно получен", "count", len(subs))
	c.JSON(http.StatusOK, subs)
}

// UpdateSubscription godoc
// @Summary      Обновить подписку
// @Description  Обновляет данные подписки по её ID
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id            path      int                  true  "ID подписки"
// @Param        subscription  body      models.Subscription  true  "Новые данные подписки"
// @Success      200  {object}  models.Subscription
// @Router       /subscriptions/{id} [put]
func (ctl *SubscriptionController) UpdateSubscription(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var sub models.Subscription
	if err := c.ShouldBindJSON(&sub); err != nil {
		ctl.log.Error("Ошибка биндинга JSON при обновлении подписки", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	sub.ID = uint(id)
	ctl.log.Info("Запрос на обновление подписки", "id", sub.ID)

	if err := ctl.service.UpdateSubscription(&sub); err != nil {
		ctl.log.Error("Не удалось обновить подписку", err, "id", sub.ID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось обновить подписку"})
		return
	}
	ctl.log.Info("Подписка успешно обновлена", "id", sub.ID)
	c.JSON(http.StatusOK, sub)
}

// DeleteSubscription godoc
// @Summary      Удалить подписку
// @Description  Удаляет подписку по её ID
// @Tags         subscriptions
// @Produce      json
// @Param        id   path      int  true  "ID подписки"
// @Success      204  {string}  string  "Удалено успешно"
// @Router       /subscriptions/{id} [delete]
func (ctl *SubscriptionController) DeleteSubscription(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	ctl.log.Info("Запрос на удаление подписки", "id", id)

	if err := ctl.service.DeleteSubscription(uint(id)); err != nil {
		ctl.log.Error("Не удалось удалить подписку", err, "id", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось удалить подписку"})
		return
	}
	ctl.log.Info("Подписка успешно удалена", "id", id)
	c.JSON(http.StatusOK, gin.H{"message": "Подписка удалена"})
}

// GetTotalPrice godoc
// @Summary      Подсчёт суммарной стоимости подписок
// @Description  Считает сумму по фильтрам user_id, service_name и датам
// @Tags         subscriptions
// @Produce      json
// @Param        user_id      query     int     false  "ID пользователя"
// @Param        service_name query     string  false  "Название сервиса"
// @Param        start_date   query     string  false  "Дата начала (YYYY-MM-DD)"
// @Param        end_date     query     string  false  "Дата окончания (YYYY-MM-DD)"
// @Success      200  {object} map[string]interface{}
// @Router       /subscriptions/total [get]
func (ctl *SubscriptionController) GetTotalPrice(c *gin.Context) {
	// query params
	startStr := c.Query("start_date")
	endStr := c.Query("end_date")
	userIDStr := c.Query("user_id")
	serviceName := c.Query("service_name")

	var (
	    start *time.Time
	    end   *time.Time
	)

	// валидация дат
	if startStr != "" {
		parsed, err := time.Parse("2006-01-02", startStr)
		if err != nil {
			ctl.log.Error("Некорректная дата начала", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный формат start_date (нужен YYYY-MM-DD)"})
			return
		}
		start = &parsed
	}
	if endStr != "" {
		parsed, err := time.Parse("2006-01-02", endStr)
		if err != nil {
			ctl.log.Error("Некорректная дата окончания", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный формат end_date (нужен YYYY-MM-DD)"})
			return
		}
		end = &parsed
	}

	// userID
	var userID *uint
	if userIDStr != "" {
		uid, err := strconv.Atoi(userIDStr)
		if err != nil {
			ctl.log.Error("Некорректный user_id", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный user_id"})
			return
		}
		uidUint := uint(uid)
		userID = &uidUint
	}

	var svcName *string
	if serviceName != "" {
		svcName = &serviceName
	}

	total, err := ctl.service.GetTotalPrice(userID, svcName, start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка подсчёта"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total_price": total,
	})
}
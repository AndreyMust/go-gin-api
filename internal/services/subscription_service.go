package services

import (
	"time"
	"go-gin-api/internal/db"
	"go-gin-api/internal/logger"
	"go-gin-api/internal/models"
)

type SubscriptionService struct {
	log logger.Logger
}

func NewSubscriptionService(log logger.Logger) *SubscriptionService {
	return &SubscriptionService{log: log}
}

func (s *SubscriptionService) CreateSubscription(sub *models.Subscription) error {
	s.log.Info("Создание подписки", "user_id", sub.UserID, "service", sub.ServiceName)
	return db.DB.Create(sub).Error
}

func (s *SubscriptionService) GetSubscription(id uint) (models.Subscription, error) {
	var sub models.Subscription
	err := db.DB.First(&sub, id).Error
	if err != nil {
		s.log.Error("Ошибка получения подписки", err, "id", id)
		return sub, err
	}
	s.log.Info("Подписка найдена", "id", id)
	return sub, nil
}

func (s *SubscriptionService) ListSubscriptions() ([]models.Subscription, error) {
	var subs []models.Subscription
	err := db.DB.Find(&subs).Error
	if err != nil {
		s.log.Error("Ошибка получения списка подписок", err)
		return nil, err
	}
	s.log.Info("Получен список подписок", "count", len(subs))
	return subs, nil
}

func (s *SubscriptionService) UpdateSubscription(sub *models.Subscription) error {
	s.log.Info("Обновление подписки", "id", sub.ID)
	return db.DB.Save(sub).Error
}

func (s *SubscriptionService) DeleteSubscription(id uint) error {
	s.log.Info("Удаление подписки", "id", id)
	return db.DB.Delete(&models.Subscription{}, id).Error
}

func (s *SubscriptionService) GetTotalPrice(userID *uint, serviceName *string, start, end *time.Time) (float64, error) {
	s.log.Info("Запрос подсчёта суммарной стоимости", "user_id", userID, "service", serviceName, "start", start, "end", end)

	var total float64
	query := db.DB.Model(&models.Subscription{})

	// Фильтр по пользователю
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}

	// Фильтр по сервису
	if serviceName != nil {
		query = query.Where("service_name = ?", *serviceName)
	}

	// Фильтр по датам (только если указаны)
	if start != nil {
		query = query.Where("start_date >= ?", *start)
	}
	if end != nil {
		query = query.Where("end_date <= ?", *end)
	}

	err := query.Select("COALESCE(SUM(price),0)").Scan(&total).Error
	if err != nil {
		s.log.Error("Ошибка подсчёта стоимости подписок", err)
		return 0, err
	}

	s.log.Info("Подсчёт завершён", "total", total)
	return total, nil
}

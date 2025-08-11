package service

import (
	"github.com/subscription/pkg/repository"
	"github.com/subscription/pkg/models"
)

// Subscription интерфейс сервиса для работы с подписками
type Subscription interface {
	CreateSubscription(req *models.CreateSubscriptionRequest) (*models.Subscription, error)         // Создание подписки
	GetSubscriptionByID(id int) (*models.Subscription, error)                                        // Получение подписки по ID
	GetAllSubscriptions() ([]models.Subscription, error)                                             // Получение всех подписок
	UpdateSubscription(id int, req *models.UpdateSubscriptionRequest) (*models.Subscription, error) // Обновление подписки
	DeleteSubscription(id int) error                                                                 // Удаление подписки
	GetFilteredSubscriptions(filter *models.SubscriptionFilter) ([]models.Subscription, error)      // Получение отфильтрованных подписок
	CalculateTotalCost(filter *models.SubscriptionFilter) (*models.CostSummaryResponse, error)      // Подсчет общей стоимости
}

// Service объединяет все сервисы
type Service struct {
	Subscription
}

// NewService создает новый экземпляр сервиса
func NewService(repos *repository.Repository) *Service {
	return &Service{
		Subscription: NewSubscriptionService(repos.Subscription),
	}
}

package repository

import (
	"github.com/jmoiron/sqlx"
	"github.com/subscription/pkg/models"
)

// Subscription интерфейс для работы с подписками в базе данных
type Subscription interface {
	Create(subscription *models.Subscription) (*models.Subscription, error)                    // Создание новой подписки
	GetByID(id int) (*models.Subscription, error)                                              // Получение подписки по ID
	GetAll() ([]models.Subscription, error)                                                    // Получение всех подписок
	Update(id int, subscription *models.UpdateSubscriptionRequest) (*models.Subscription, error) // Обновление подписки
	Delete(id int) error                                                                        // Удаление подписки
	GetFilteredSubscriptions(filter *models.SubscriptionFilter) ([]models.Subscription, error) // Получение подписок с фильтрацией
	CalculateTotalCost(filter *models.SubscriptionFilter) (*models.CostSummaryResponse, error) // Подсчет общей стоимости
}

// Repository объединяет все репозитории
type Repository struct {
	Subscription
}

// NewRepository создает новый экземпляр репозитория
func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		Subscription: NewSubscriptionRepository(db),
	}
}

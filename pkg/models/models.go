package models

import (
	"time"
	"github.com/google/uuid"
)

// Subscription представляет модель подписки
type Subscription struct {
	ID          int        `json:"id" db:"id"`                             // Уникальный идентификатор подписки
	ServiceName string     `json:"service_name" db:"service_name"`         // Название сервиса подписки
	Price       int        `json:"price" db:"price"`                       // Стоимость месячной подписки в рублях  
	UserID      uuid.UUID  `json:"user_id" db:"user_id"`                   // ID пользователя в формате UUID
	StartDate   string     `json:"start_date" db:"start_date"`             // Дата начала подписки (формат MM-YYYY)
	EndDate     *string    `json:"end_date,omitempty" db:"end_date"`       // Дата окончания подписки (опционально)
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`             // Время создания записи
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`             // Время последнего обновления
}

// CreateSubscriptionRequest структура для создания подписки
type CreateSubscriptionRequest struct {
	ServiceName string    `json:"service_name" binding:"required"`  // Название сервиса (обязательное поле)
	Price       int       `json:"price" binding:"required,gt=0"`    // Стоимость должна быть больше 0
	UserID      uuid.UUID `json:"user_id" binding:"required"`       // UUID пользователя (обязательное)
	StartDate   string    `json:"start_date" binding:"required"`    // Дата начала в формате MM-YYYY
	EndDate     *string   `json:"end_date,omitempty"`               // Опциональная дата окончания
}

// UpdateSubscriptionRequest структура для обновления подписки
type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty"`  // Опциональное название сервиса
	Price       *int    `json:"price,omitempty"`         // Опциональная стоимость
	StartDate   *string `json:"start_date,omitempty"`    // Опциональная дата начала
	EndDate     *string `json:"end_date,omitempty"`      // Опциональная дата окончания
}

// SubscriptionFilter структура для фильтрации подписок
type SubscriptionFilter struct {
	UserID      *uuid.UUID `form:"user_id"`        // Фильтр по ID пользователя
	ServiceName *string    `form:"service_name"`   // Фильтр по названию сервиса
	StartPeriod *string    `form:"start_period"`   // Начало периода для подсчета (MM-YYYY)
	EndPeriod   *string    `form:"end_period"`     // Конец периода для подсчета (MM-YYYY)
}

// CostSummaryResponse структура ответа для подсчета суммарной стоимости
type CostSummaryResponse struct {
	TotalCost     int                    `json:"total_cost"`      // Общая стоимость за период
	Count         int                    `json:"count"`           // Количество подписок
	Period        string                 `json:"period"`          // Период подсчета
	Subscriptions []SubscriptionSummary  `json:"subscriptions"`   // Детали подписок
}

// SubscriptionSummary краткая информация о подписке для отчета
type SubscriptionSummary struct {
	ServiceName string    `json:"service_name"`  // Название сервиса
	Price       int       `json:"price"`         // Стоимость подписки
	UserID      uuid.UUID `json:"user_id"`       // ID пользователя
	StartDate   string    `json:"start_date"`    // Дата начала
	EndDate     *string   `json:"end_date"`      // Дата окончания
}

// ErrorResponse структура для ошибок API
type ErrorResponse struct {
	Error   string `json:"error"`             // Сообщение об ошибке
	Message string `json:"message,omitempty"` // Дополнительное сообщение
}

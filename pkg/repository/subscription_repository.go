package repository

import (
	"database/sql"
	"fmt"
	"time"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/subscription/pkg/models"
)

// SubscriptionRepository реализует интерфейс Subscription для работы с PostgreSQL
type SubscriptionRepository struct {
	db *sqlx.DB
}

// NewSubscriptionRepository создает новый экземпляр SubscriptionRepository
func NewSubscriptionRepository(db *sqlx.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

// Create создает новую подписку в базе данных
func (r *SubscriptionRepository) Create(subscription *models.Subscription) (*models.Subscription, error) {
	query := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at
	`

	now := time.Now()
	subscription.CreatedAt = now
	subscription.UpdatedAt = now

	row := r.db.QueryRowx(query,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
		subscription.CreatedAt,
		subscription.UpdatedAt,
	)

	var result models.Subscription
	err := row.StructScan(&result)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания подписки: %w", err)
	}

	return &result, nil
}

// GetByID возвращает подписку по ID
func (r *SubscriptionRepository) GetByID(id int) (*models.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1
	`

	var subscription models.Subscription
	err := r.db.Get(&subscription, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("подписка с ID %d не найдена", id)
		}
		return nil, fmt.Errorf("ошибка получения подписки: %w", err)
	}

	return &subscription, nil
}

// GetAll возвращает все подписки
func (r *SubscriptionRepository) GetAll() ([]models.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		ORDER BY created_at DESC
	`

	var subscriptions []models.Subscription
	err := r.db.Select(&subscriptions, query)
	if err != nil {
		return nil, fmt.Errorf("ошибка получения всех подписок: %w", err)
	}

	return subscriptions, nil
}

// Update обновляет подписку
func (r *SubscriptionRepository) Update(id int, req *models.UpdateSubscriptionRequest) (*models.Subscription, error) {
	// Сначала проверяем, существует ли подписка
	_, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Строим динамический запрос для обновления только переданных полей
	setParts := []string{"updated_at = $1"}
	args := []interface{}{time.Now()}
	argIndex := 2

	if req.ServiceName != nil {
		setParts = append(setParts, fmt.Sprintf("service_name = $%d", argIndex))
		args = append(args, *req.ServiceName)
		argIndex++
	}

	if req.Price != nil {
		setParts = append(setParts, fmt.Sprintf("price = $%d", argIndex))
		args = append(args, *req.Price)
		argIndex++
	}

	if req.StartDate != nil {
		setParts = append(setParts, fmt.Sprintf("start_date = $%d", argIndex))
		args = append(args, *req.StartDate)
		argIndex++
	}

	if req.EndDate != nil {
		setParts = append(setParts, fmt.Sprintf("end_date = $%d", argIndex))
		args = append(args, *req.EndDate)
		argIndex++
	}

	query := fmt.Sprintf(`
		UPDATE subscriptions
		SET %s
		WHERE id = $%d
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at
	`, strings.Join(setParts, ", "), argIndex)

	args = append(args, id)

	var result models.Subscription
	err = r.db.Get(&result, query, args...)
	if err != nil {
		return nil, fmt.Errorf("ошибка обновления подписки: %w", err)
	}

	return &result, nil
}

// Delete удаляет подписку
func (r *SubscriptionRepository) Delete(id int) error {
	query := `DELETE FROM subscriptions WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("ошибка удаления подписки: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка проверки результата удаления: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("подписка с ID %d не найдена", id)
	}

	return nil
}

// GetFilteredSubscriptions возвращает подписки с фильтрацией
func (r *SubscriptionRepository) GetFilteredSubscriptions(filter *models.SubscriptionFilter) ([]models.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE 1=1
	`

	args := []interface{}{}
	argIndex := 1

	// Добавляем условия фильтрации
	if filter.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argIndex)
		args = append(args, *filter.UserID)
		argIndex++
	}

	if filter.ServiceName != nil {
		query += fmt.Sprintf(" AND LOWER(service_name) LIKE LOWER($%d)", argIndex)
		args = append(args, "%"+*filter.ServiceName+"%")
		argIndex++
	}

	if filter.StartPeriod != nil {
		query += fmt.Sprintf(" AND start_date >= $%d", argIndex)
		args = append(args, *filter.StartPeriod)
		argIndex++
	}

	if filter.EndPeriod != nil {
		query += fmt.Sprintf(" AND (end_date IS NULL OR end_date <= $%d)", argIndex)
		args = append(args, *filter.EndPeriod)
		argIndex++
	}

	query += " ORDER BY created_at DESC"

	var subscriptions []models.Subscription
	err := r.db.Select(&subscriptions, query, args...)
	if err != nil {
		return nil, fmt.Errorf("ошибка получения отфильтрованных подписок: %w", err)
	}

	return subscriptions, nil
}

// CalculateTotalCost подсчитывает общую стоимость подписок за период
func (r *SubscriptionRepository) CalculateTotalCost(filter *models.SubscriptionFilter) (*models.CostSummaryResponse, error) {
	// Получаем отфильтрованные подписки
	subscriptions, err := r.GetFilteredSubscriptions(filter)
	if err != nil {
		return nil, err
	}

	totalCost := 0
	summaries := make([]models.SubscriptionSummary, 0, len(subscriptions))

	// Подсчитываем общую стоимость и создаем сводку
	for _, sub := range subscriptions {
		totalCost += sub.Price

		summaries = append(summaries, models.SubscriptionSummary{
			ServiceName: sub.ServiceName,
			Price:       sub.Price,
			UserID:      sub.UserID,
			StartDate:   sub.StartDate,
			EndDate:     sub.EndDate,
		})
	}

	// Формируем описание периода
	period := "Все время"
	if filter.StartPeriod != nil && filter.EndPeriod != nil {
		period = fmt.Sprintf("%s - %s", *filter.StartPeriod, *filter.EndPeriod)
	} else if filter.StartPeriod != nil {
		period = fmt.Sprintf("С %s", *filter.StartPeriod)
	} else if filter.EndPeriod != nil {
		period = fmt.Sprintf("До %s", *filter.EndPeriod)
	}

	return &models.CostSummaryResponse{
		TotalCost:     totalCost,
		Count:         len(subscriptions),
		Period:        period,
		Subscriptions: summaries,
	}, nil
}

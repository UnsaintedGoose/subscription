package service

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/subscription/pkg/models"
	"github.com/subscription/pkg/repository"
)

// SubscriptionService реализует бизнес-логику для работы с подписками
type SubscriptionService struct {
	repo repository.Subscription
}

// NewSubscriptionService создает новый экземпляр SubscriptionService
func NewSubscriptionService(repo repository.Subscription) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

// CreateSubscription создает новую подписку с валидацией
func (s *SubscriptionService) CreateSubscription(req *models.CreateSubscriptionRequest) (*models.Subscription, error) {
	// Валидация данных
	if err := s.validateSubscriptionRequest(req); err != nil {
		return nil, err
	}

	// Создаем модель подписки
	subscription := &models.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}

	// Валидация дат
	if err := s.validateDates(subscription.StartDate, subscription.EndDate); err != nil {
		return nil, err
	}

	// Сохраняем в базе данных
	return s.repo.Create(subscription)
}

// GetSubscriptionByID возвращает подписку по ID
func (s *SubscriptionService) GetSubscriptionByID(id int) (*models.Subscription, error) {
	if id <= 0 {
		return nil, fmt.Errorf("некорректный ID подписки: %d", id)
	}

	return s.repo.GetByID(id)
}

// GetAllSubscriptions возвращает все подписки
func (s *SubscriptionService) GetAllSubscriptions() ([]models.Subscription, error) {
	return s.repo.GetAll()
}

// UpdateSubscription обновляет подписку
func (s *SubscriptionService) UpdateSubscription(id int, req *models.UpdateSubscriptionRequest) (*models.Subscription, error) {
	if id <= 0 {
		return nil, fmt.Errorf("некорректный ID подписки: %d", id)
	}

	// Валидация обновляемых данных
	if err := s.validateUpdateRequest(req); err != nil {
		return nil, err
	}

	return s.repo.Update(id, req)
}

// DeleteSubscription удаляет подписку
func (s *SubscriptionService) DeleteSubscription(id int) error {
	if id <= 0 {
		return fmt.Errorf("некорректный ID подписки: %d", id)
	}

	return s.repo.Delete(id)
}

// GetFilteredSubscriptions возвращает отфильтрованные подписки
func (s *SubscriptionService) GetFilteredSubscriptions(filter *models.SubscriptionFilter) ([]models.Subscription, error) {
	// Валидация фильтров
	if err := s.validateFilter(filter); err != nil {
		return nil, err
	}

	return s.repo.GetFilteredSubscriptions(filter)
}

// CalculateTotalCost подсчитывает общую стоимость подписок
func (s *SubscriptionService) CalculateTotalCost(filter *models.SubscriptionFilter) (*models.CostSummaryResponse, error) {
	// Валидация фильтров
	if err := s.validateFilter(filter); err != nil {
		return nil, err
	}

	return s.repo.CalculateTotalCost(filter)
}

// validateSubscriptionRequest валидирует запрос создания подписки
func (s *SubscriptionService) validateSubscriptionRequest(req *models.CreateSubscriptionRequest) error {
	if req.ServiceName == "" {
		return fmt.Errorf("название сервиса не может быть пустым")
	}

	if len(req.ServiceName) > 255 {
		return fmt.Errorf("название сервиса слишком длинное (максимум 255 символов)")
	}

	if req.Price <= 0 {
		return fmt.Errorf("стоимость должна быть больше 0")
	}

	if req.Price > 1000000 {
		return fmt.Errorf("стоимость не может превышать 1,000,000 рублей")
	}

	if req.StartDate == "" {
		return fmt.Errorf("дата начала подписки обязательна")
	}

	return nil
}

// validateUpdateRequest валидирует запрос обновления подписки
func (s *SubscriptionService) validateUpdateRequest(req *models.UpdateSubscriptionRequest) error {
	if req.ServiceName != nil {
		if *req.ServiceName == "" {
			return fmt.Errorf("название сервиса не может быть пустым")
		}
		if len(*req.ServiceName) > 255 {
			return fmt.Errorf("название сервиса слишком длинное (максимум 255 символов)")
		}
	}

	if req.Price != nil {
		if *req.Price <= 0 {
			return fmt.Errorf("стоимость должна быть больше 0")
		}
		if *req.Price > 1000000 {
			return fmt.Errorf("стоимость не может превышать 1,000,000 рублей")
		}
	}

	// Валидация дат, если они переданы
	if req.StartDate != nil || req.EndDate != nil {
		startDate := ""
		if req.StartDate != nil {
			startDate = *req.StartDate
		}

		var endDate *string
		if req.EndDate != nil {
			endDate = req.EndDate
		}

		if err := s.validateDates(startDate, endDate); err != nil {
			return err
		}
	}

	return nil
}

// validateDates валидирует формат дат подписки
func (s *SubscriptionService) validateDates(startDate string, endDate *string) error {
	// Проверка формата даты начала (MM-YYYY)
	datePattern := regexp.MustCompile(`^(0[1-9]|1[0-2])-([0-9]{4})$`)

	if startDate != "" {
		if !datePattern.MatchString(startDate) {
			return fmt.Errorf("неправильный формат даты начала. Ожидается MM-YYYY, получено: %s", startDate)
		}

		// Проверяем, что год разумный
		parts := regexp.MustCompile(`-`).Split(startDate, 2)
		year, _ := strconv.Atoi(parts[1])
		currentYear := time.Now().Year()
		if year < 2000 || year > currentYear+10 {
			return fmt.Errorf("год даты начала должен быть между 2000 и %d", currentYear+10)
		}
	}

	// Проверка формата даты окончания (если указана)
	if endDate != nil && *endDate != "" {
		if !datePattern.MatchString(*endDate) {
			return fmt.Errorf("неправильный формат даты окончания. Ожидается MM-YYYY, получено: %s", *endDate)
		}

		// Проверяем, что дата окончания позже даты начала
		if startDate != "" && *endDate <= startDate {
			return fmt.Errorf("дата окончания (%s) должна быть позже даты начала (%s)", *endDate, startDate)
		}
	}

	return nil
}

// validateFilter валидирует фильтры для поиска подписок
func (s *SubscriptionService) validateFilter(filter *models.SubscriptionFilter) error {
	if filter == nil {
		return nil
	}

	// Валидация периодов, если они указаны
	if filter.StartPeriod != nil && *filter.StartPeriod != "" {
		if err := s.validateDates(*filter.StartPeriod, nil); err != nil {
			return fmt.Errorf("ошибка валидации начального периода: %w", err)
		}
	}

	if filter.EndPeriod != nil && *filter.EndPeriod != "" {
		if err := s.validateDates(*filter.EndPeriod, nil); err != nil {
			return fmt.Errorf("ошибка валидации конечного периода: %w", err)
		}
	}

	// Проверяем, что начальный период не позже конечного
	if filter.StartPeriod != nil && filter.EndPeriod != nil && 
		*filter.StartPeriod != "" && *filter.EndPeriod != "" {
		if *filter.StartPeriod > *filter.EndPeriod {
			return fmt.Errorf("начальный период (%s) не может быть позже конечного периода (%s)", 
				*filter.StartPeriod, *filter.EndPeriod)
		}
	}

	return nil
}

package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/subscription/pkg/service"
)

// Handler содержит все обработчики HTTP запросов
type Handler struct {
	services *service.Service
}

// NewHandler создает новый экземпляр Handler
func NewHandler(services *service.Service) *Handler {
	return &Handler{
		services: services,
	}
}

// InitRoutes инициализирует маршруты API
func (h *Handler) InitRoutes(router *gin.Engine) {
	// Группа API версии 1
	api := router.Group("/api/v1")
	{
		// Маршруты для работы с подписками
		subscriptions := api.Group("/subscriptions")
		{
			subscriptions.POST("/", h.createSubscription)           // Создание подписки
			subscriptions.GET("/", h.getSubscriptions)              // Получение всех подписок (с фильтрацией)
			subscriptions.GET("/:id", h.getSubscriptionByID)        // Получение подписки по ID
			subscriptions.PUT("/:id", h.updateSubscription)         // Обновление подписки
			subscriptions.DELETE("/:id", h.deleteSubscription)      // Удаление подписки
			subscriptions.GET("/cost-summary", h.getCostSummary)    // Подсчет суммарной стоимости
		}
	}

	// Маршрут для проверки здоровья сервиса
	router.GET("/health", h.healthCheck)
}

// healthCheck проверяет состояние сервиса
// @Summary Проверка состояния сервиса
// @Description Возвращает статус работы сервиса
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func (h *Handler) healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status":  "ok",
		"message": "Subscription service is running",
	})
}

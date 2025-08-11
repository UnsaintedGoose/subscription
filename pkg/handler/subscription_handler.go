package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/subscription/pkg/models"
)

// createSubscription создает новую подписку
// @Summary Создание новой подписки
// @Description Создает новую подписку пользователя на сервис
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body models.CreateSubscriptionRequest true "Данные подписки"
// @Success 201 {object} models.Subscription
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/subscriptions [post]
func (h *Handler) createSubscription(c *gin.Context) {
	var req models.CreateSubscriptionRequest

	// Валидация JSON входных данных
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Неверные входные данные",
			Message: err.Error(),
		})
		return
	}

	// Создание подписки через сервис
	subscription, err := h.services.Subscription.CreateSubscription(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Ошибка создания подписки",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, subscription)
}

// getSubscriptions получает все подписки с возможностью фильтрации
// @Summary Получение списка подписок
// @Description Возвращает список всех подписок с возможностью фильтрации по пользователю и сервису
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param user_id query string false "UUID пользователя для фильтрации"
// @Param service_name query string false "Название сервиса для фильтрации"
// @Param start_period query string false "Начальный период фильтрации (MM-YYYY)"
// @Param end_period query string false "Конечный период фильтрации (MM-YYYY)"
// @Success 200 {array} models.Subscription
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/subscriptions [get]
func (h *Handler) getSubscriptions(c *gin.Context) {
	var filter models.SubscriptionFilter

	// Парсинг параметров фильтрации из query string
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Неверные параметры фильтрации",
			Message: err.Error(),
		})
		return
	}

	// Получение подписок через сервис
	subscriptions, err := h.services.Subscription.GetFilteredSubscriptions(&filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Ошибка получения подписок",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, subscriptions)
}

// getSubscriptionByID получает подписку по ID
// @Summary Получение подписки по ID
// @Description Возвращает подписку с указанным ID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path int true "ID подписки"
// @Success 200 {object} models.Subscription
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/subscriptions/{id} [get]
func (h *Handler) getSubscriptionByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Неверный ID подписки",
			Message: "ID должен быть числом",
		})
		return
	}

	subscription, err := h.services.Subscription.GetSubscriptionByID(id)
	if err != nil {
		if err.Error() == "подписка не найдена" {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "Подписка не найдена",
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Ошибка получения подписки",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, subscription)
}

// updateSubscription обновляет подписку
// @Summary Обновление подписки
// @Description Обновляет данные подписки с указанным ID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path int true "ID подписки"
// @Param subscription body models.UpdateSubscriptionRequest true "Данные для обновления"
// @Success 200 {object} models.Subscription
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/subscriptions/{id} [put]
func (h *Handler) updateSubscription(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Неверный ID подписки",
			Message: "ID должен быть числом",
		})
		return
	}

	var req models.UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Неверные входные данные",
			Message: err.Error(),
		})
		return
	}

	subscription, err := h.services.Subscription.UpdateSubscription(id, &req)
	if err != nil {
		if err.Error() == "подписка не найдена" {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "Подписка не найдена",
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Ошибка обновления подписки",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, subscription)
}

// deleteSubscription удаляет подписку
// @Summary Удаление подписки
// @Description Удаляет подписку с указанным ID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path int true "ID подписки"
// @Success 200 {object} map[string]string
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/subscriptions/{id} [delete]
func (h *Handler) deleteSubscription(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Неверный ID подписки",
			Message: "ID должен быть числом",
		})
		return
	}

	err = h.services.Subscription.DeleteSubscription(id)
	if err != nil {
		if err.Error() == "подписка не найдена" {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "Подписка не найдена",
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Ошибка удаления подписки",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Подписка успешно удалена",
	})
}

// getCostSummary подсчитывает суммарную стоимость подписок
// @Summary Подсчет суммарной стоимости подписок
// @Description Возвращает суммарную стоимость всех подписок за указанный период с возможностью фильтрации
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param user_id query string false "UUID пользователя для фильтрации"
// @Param service_name query string false "Название сервиса для фильтрации"
// @Param start_period query string false "Начальный период (MM-YYYY)"
// @Param end_period query string false "Конечный период (MM-YYYY)"
// @Success 200 {object} models.CostSummaryResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/subscriptions/cost-summary [get]
func (h *Handler) getCostSummary(c *gin.Context) {
	var filter models.SubscriptionFilter

	// Парсинг параметров фильтрации
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Неверные параметры фильтрации",
			Message: err.Error(),
		})
		return
	}

	// Подсчет стоимости через сервис
	summary, err := h.services.Subscription.CalculateTotalCost(&filter)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Ошибка подсчета стоимости",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, summary)
}

package http

import (
	"net/http"
	"subscription-service/internal/domain"
	"subscription-service/internal/service"
	"subscription-service/pkg/errors"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

type Handler struct {
	service  service.Service
	logger   *zap.Logger
	validate *validator.Validate
}

func NewHandler(s service.Service, logger *zap.Logger) *Handler {
	return &Handler{
		service:  s,
		logger:   logger,
		validate: validator.New(),
	}
}

// @Summary Create a new subscription
// @Description Create a new subscription record
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body domain.Subscription true "Subscription data"
// @Success 201 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions [post]

// Create — создаём подписку
func (h *Handler) Create(c *gin.Context) {
	var req domain.Subscription
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewBadRequest("неверное тело запроса", err))
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.Error(errors.NewBadRequest("валидация не пройдена", err))
		return
	}

	id, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})
}

// @Summary Get subscription by ID
// @Description Retrieve a single subscription by its ID
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} domain.Subscription
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{id} [get]

// GetByID — получаем подписку по ID
func (h *Handler) GetByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.Error(errors.NewBadRequest("id обязателен", nil))
		return
	}

	sub, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, sub)
}

// @Summary List subscriptions with filters
// @Description Retrieve a list of subscriptions with optional filters
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "User ID"
// @Param service_name query string false "Service Name"
// @Success 200 {array} domain.Subscription
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions [get]

// GetList — получаем список подписок
func (h *Handler) GetList(c *gin.Context) {
	var filter domain.SubscriptionFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.Error(errors.NewBadRequest("неверные параметры запроса", err))
		return
	}

	if err := h.validate.Struct(filter); err != nil {
		c.Error(errors.NewBadRequest("валидация фильтра не пройдена", err))
		return
	}

	subs, err := h.service.GetList(c.Request.Context(), filter)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, subs)
}

// @Summary Update a subscription
// @Description Update an existing subscription by ID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Param subscription body domain.Subscription true "Updated subscription data"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{id} [put]

// Update — обновляем подписку
func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.Error(errors.NewBadRequest("id обязателен", nil))
		return
	}

	var req domain.Subscription
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewBadRequest("неверное тело запроса", err))
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.Error(errors.NewBadRequest("валидация не пройдена", err))
		return
	}

	if err := h.service.Update(c.Request.Context(), id, req); err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "обновлено успешно"})
}

// @Summary Delete a subscription
// @Description Delete a subscription by its ID
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{id} [delete]

// Delete — удаляем подписку
func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.Error(errors.NewBadRequest("id обязателен", nil))
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "удалено успешно"})
}

// @Summary Calculate total cost for a period
// @Description Calculate total cost of subscriptions for a given user and service within a date range
// @Tags subscriptions
// @Produce json
// @Param user_id query string true "User ID"
// @Param service_name query string true "Service Name"
// @Param start_date query string true "Start date (MM-YYYY)"
// @Param end_date query string true "End date (MM-YYYY)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/cost [get]

// GetTotalCost — получаем сумму подписок за период
func (h *Handler) GetTotalCost(c *gin.Context) {
	var filter domain.CostFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.Error(errors.NewBadRequest("неверные параметры запроса", err))
		return
	}

	if err := h.validate.Struct(filter); err != nil {
		c.Error(errors.NewBadRequest("валидация фильтра не пройдена", err))
		return
	}

	total, err := h.service.GetTotalCost(c.Request.Context(), filter)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":      filter.UserID,
		"service_name": filter.ServiceName,
		"total_cost":   total,
		"currency":     "RUB",
		"period":       filter.StartDate + " - " + filter.EndDate,
	})
}

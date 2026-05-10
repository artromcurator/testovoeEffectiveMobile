package handler

import (
	"errors"
	"net/http"

	"github.com/forIinRanger/subscriptions-service/internal/model"
	"github.com/forIinRanger/subscriptions-service/internal/repository"
	"github.com/forIinRanger/subscriptions-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Handler struct {
	svc    *service.SubscriptionService
	logger *zap.Logger
}

func New(svc *service.SubscriptionService, logger *zap.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	subs := rg.Group("/subscriptions")
	{
		subs.POST("", h.Create)
		subs.GET("", h.List)
		subs.GET("/:id", h.GetByID)
		subs.PUT("/:id", h.Update)
		subs.DELETE("/:id", h.Delete)
	}
	rg.GET("/subscriptions/total-cost", h.TotalCost)
}

// Create godoc
// @Summary      Создать подписку
// @Description  Добавить подписку пользователю
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        body  body      model.CreateSubscriptionRequest  true  "Subscription data"
// @Success      201   {object}  model.Subscription
// @Failure      400   {object}  model.ErrorResponse
// @Failure      500   {object}  model.ErrorResponse
// @Router       /subscriptions [post]
func (h *Handler) Create(c *gin.Context) {
	var req model.CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("create: invalid request body", zap.Error(err))
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	sub, err := h.svc.Create(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("create: service error", zap.Error(err))
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, sub)
}

// GetByID godoc
// @Summary      Получить подписку
// @Description  Получить подписку по uuid
// @Tags         subscriptions
// @Produce      json
// @Param        id   path      string  true  "Subscription UUID"
// @Success      200  {object}  model.Subscription
// @Failure      400  {object}  model.ErrorResponse
// @Failure      404  {object}  model.ErrorResponse
// @Router       /subscriptions/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, err := parseUUID(c, "id")
	if err != nil {
		return
	}

	sub, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, model.ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, sub)
}

// List godoc
// @Summary      Список подписок
// @Description  Вывести список подписок с опциональными фильтрами
// @Tags         subscriptions
// @Produce      json
// @Param        user_id       query     string  false  "Filter by user UUID"
// @Param        service_name  query     string  false  "Filter by service name (partial match)"
// @Success      200           {array}   model.Subscription
// @Failure      400           {object}  model.ErrorResponse
// @Failure      500           {object}  model.ErrorResponse
// @Router       /subscriptions [get]
func (h *Handler) List(c *gin.Context) {
	userID := queryParam(c, "user_id")
	serviceName := queryParam(c, "service_name")

	subs, err := h.svc.List(c.Request.Context(), userID, serviceName)
	if err != nil {
		h.logger.Error("list: service error", zap.Error(err))
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	if subs == nil {
		subs = []*model.Subscription{}
	}
	c.JSON(http.StatusOK, subs)
}

// Update godoc
// @Summary      Обновить подписку
// @Description  Частично обновить подписку только по разрешенным полям
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id    path      string                           true  "Subscription UUID"
// @Param        body  body      model.UpdateSubscriptionRequest  true  "Fields to update"
// @Success      200   {object}  model.Subscription
// @Failure      400   {object}  model.ErrorResponse
// @Failure      404   {object}  model.ErrorResponse
// @Failure      500   {object}  model.ErrorResponse
// @Router       /subscriptions/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id, err := parseUUID(c, "id")
	if err != nil {
		return
	}

	var req model.UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("update: invalid request body", zap.Error(err))
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	sub, err := h.svc.Update(c.Request.Context(), id, &req)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, model.ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, sub)
}

// Delete godoc
// @Summary      Удалить подписку
// @Description  Удалить подписку по uuid
// @Tags         subscriptions
// @Produce      json
// @Param        id   path      string  true  "Subscription UUID"
// @Success      204  "No Content"
// @Failure      400  {object}  model.ErrorResponse
// @Failure      404  {object}  model.ErrorResponse
// @Router       /subscriptions/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id, err := parseUUID(c, "id")
	if err != nil {
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, model.ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// TotalCost godoc
// @Summary      Полная стоимость подписки
// @Description  Вычисляет полную стоимость подписки за период с учетом фильтров
// @Tags         subscriptions
// @Produce      json
// @Param        from          query     string  true   "Period start (MM-YYYY)"
// @Param        to            query     string  true   "Period end (MM-YYYY)"
// @Param        user_id       query     string  false  "Filter by user UUID"
// @Param        service_name  query     string  false  "Filter by service name"
// @Success      200           {object}  model.TotalCostResponse
// @Failure      400           {object}  model.ErrorResponse
// @Failure      500           {object}  model.ErrorResponse
// @Router       /subscriptions/total-cost [get]
func (h *Handler) TotalCost(c *gin.Context) {
	var req model.TotalCostRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.logger.Warn("total-cost: invalid query params", zap.Error(err))
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	resp, err := h.svc.TotalCost(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("total-cost: service error", zap.Error(err))
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ---- helpers ----

func parseUUID(c *gin.Context, param string) (uuid.UUID, error) {
	raw := c.Param(param)
	id, err := uuid.Parse(raw)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid UUID: " + raw})
		return uuid.Nil, err
	}
	return id, nil
}

func queryParam(c *gin.Context, key string) *string {
	v := c.Query(key)
	if v == "" {
		return nil
	}
	return &v
}

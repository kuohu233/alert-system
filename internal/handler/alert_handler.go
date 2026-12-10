package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kuohu233/alert-system/pkg/kafka"

	"github.com/kuohu233/alert-system/internal/model"
	"github.com/kuohu233/alert-system/internal/service"
)

//type AlertHandler struct {
//	svc service.AlertService
//}

type AlertHandler struct {
	svc      service.AlertService
	producer *kafka.AlertProducer
}

func NewAlertHandler(svc service.AlertService, producer *kafka.AlertProducer) *AlertHandler {
	return &AlertHandler{svc: svc, producer: producer}
}

//func NewAlertHandler(svc service.AlertService) *AlertHandler {
//	return &AlertHandler{svc: svc}
//}

func (h *AlertHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "alert rule not found"))
	case errors.Is(err, service.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
	default:
		log.Printf("internal error: %v", err)
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "internal server error"))
	}
}

// POST /api/v1/rules
func (h *AlertHandler) CreateRule(c *gin.Context) {
	var rule model.AlertRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "invalid JSON body"))
		return
	}
	if err := h.svc.CreateRule(&rule); err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, model.SuccessResponse(rule))
}

// GET /api/v1/rules
func (h *AlertHandler) ListRules(c *gin.Context) {
	rules, err := h.svc.ListRules()
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(rules))
}

// GET /api/v1/rules/:id
func (h *AlertHandler) GetRule(c *gin.Context) {
	rule, err := h.svc.GetRule(c.Param("id"))
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(rule))
}

// PUT /api/v1/rules/:id
func (h *AlertHandler) UpdateRule(c *gin.Context) {
	var rule model.AlertRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "invalid JSON body"))
		return
	}
	rule.ID = c.Param("id")
	if err := h.svc.UpdateRule(&rule); err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(rule))
}

// DELETE /api/v1/rules/:id
func (h *AlertHandler) DeleteRule(c *gin.Context) {
	if err := h.svc.DeleteRule(c.Param("id")); err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

// GET /api/v1/events
//
//	func (h *AlertHandler) ListEvents(c *gin.Context) {
//		events, err := h.svc.ListEvents()
//		if err != nil {
//			h.handleError(c, err)
//			return
//		}
//		c.JSON(http.StatusOK, model.SuccessResponse(events))
//	}
//
// GET /api/v1/events?rule_id=&cluster_id=&limit=20&offset=0
func (h *AlertHandler) ListEvents(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	events, err := h.svc.ListEvents(model.EventQuery{
		RuleID:    c.Query("rule_id"),
		ClusterID: c.Query("cluster_id"),
		Limit:     limit,
		Offset:    offset,
	})
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(events))
}

func (h *AlertHandler) RegisterRoutes(r *gin.Engine, authMW gin.HandlerFunc) {
	v1 := r.Group("/api/v1")
	v1.Use(authMW) // 这一组全部需要认证
	{
		rules := v1.Group("/rules")
		rules.POST("", h.CreateRule)
		rules.GET("", h.ListRules)
		rules.GET("/:id", h.GetRule)
		rules.PUT("/:id", h.UpdateRule)
		rules.DELETE("/:id", h.DeleteRule)

		v1.GET("/events", h.ListEvents)
		v1.POST("/events/trigger", h.TriggerEvent)
	}
}

// POST /api/v1/events/trigger  （临时测试用）
func (h *AlertHandler) TriggerEvent(c *gin.Context) {
	var event model.AlertEvent
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "invalid JSON body"))
		return
	}
	event.ID = uuid.NewString()
	event.Status = "firing"
	event.FiredAt = time.Now()

	if err := h.producer.SendAlert(c.Request.Context(), &event); err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, model.SuccessResponse(event))
}

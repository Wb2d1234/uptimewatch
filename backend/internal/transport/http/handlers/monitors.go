package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Wb2d1234/uptimewatch/backend/internal/domain"
	"github.com/Wb2d1234/uptimewatch/backend/internal/security"
	"github.com/Wb2d1234/uptimewatch/backend/internal/service"
	"github.com/Wb2d1234/uptimewatch/backend/internal/transport/http/dto"
	"github.com/Wb2d1234/uptimewatch/backend/internal/transport/http/middleware"
)

type MonitorHandler struct {
	svc *service.MonitorService
}

func NewMonitorHandler(svc *service.MonitorService) *MonitorHandler {
	return &MonitorHandler{svc: svc}
}

func (h *MonitorHandler) List(c *gin.Context) {
	list, err := h.svc.List(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	out := make([]dto.MonitorResponse, 0, len(list))
	for i := range list {
		out = append(out, toMonitorResponse(&list[i]))
	}
	c.JSON(http.StatusOK, out)
}

func (h *MonitorHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	m, err := h.svc.Get(c.Request.Context(), middleware.UserID(c), id)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toMonitorResponse(m))
}

func (h *MonitorHandler) Create(c *gin.Context) {
	m, ok := bindMonitor(c)
	if !ok {
		return
	}
	created, err := h.svc.Create(c.Request.Context(), middleware.UserID(c), m)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toMonitorResponse(created))
}

func (h *MonitorHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	m, ok := bindMonitor(c)
	if !ok {
		return
	}
	updated, err := h.svc.Update(c.Request.Context(), middleware.UserID(c), id, m)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toMonitorResponse(updated))
}

func (h *MonitorHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), middleware.UserID(c), id); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *MonitorHandler) fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "monitor not found"})
	case errors.Is(err, security.ErrForbiddenTarget):
		c.JSON(http.StatusBadRequest, gin.H{"error": "this address is not allowed (private, local or reserved network)"})
	case errors.Is(err, security.ErrInvalidURL):
		c.JSON(http.StatusBadRequest, gin.H{"error": "url must be a valid public http(s) address"})
	case errors.Is(err, domain.ErrLimitReached):
		c.JSON(http.StatusForbidden, gin.H{"error": "monitor limit reached"})
	default:
		slog.Error("monitors", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return 0, false
	}
	return id, true
}

func bindMonitor(c *gin.Context) (*domain.Monitor, bool) {
	var req dto.MonitorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid body: name (max 100), url, interval_sec 30-3600, timeout_sec 1-30, expected_status 100-599",
		})
		return nil, false
	}
	if strings.TrimSpace(req.Name) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name must not be blank"})
		return nil, false
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	return &domain.Monitor{
		Name:           req.Name,
		URL:            req.URL,
		IntervalSec:    req.IntervalSec,
		TimeoutSec:     req.TimeoutSec,
		ExpectedStatus: req.ExpectedStatus,
		IsActive:       active,
	}, true
}

func toMonitorResponse(m *domain.Monitor) dto.MonitorResponse {
	return dto.MonitorResponse{
		ID: m.ID, Name: m.Name, URL: m.URL,
		IntervalSec: m.IntervalSec, TimeoutSec: m.TimeoutSec, ExpectedStatus: m.ExpectedStatus,
		IsActive: m.IsActive, LastIsUp: m.LastIsUp, CreatedAt: m.CreatedAt,
	}
}

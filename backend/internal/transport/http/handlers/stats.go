package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Wb2d1234/uptimewatch/backend/internal/domain"
	"github.com/Wb2d1234/uptimewatch/backend/internal/service"
	"github.com/Wb2d1234/uptimewatch/backend/internal/transport/http/dto"
	"github.com/Wb2d1234/uptimewatch/backend/internal/transport/http/middleware"
)

type StatsHandler struct {
	svc *service.StatsService
}

func NewStatsHandler(svc *service.StatsService) *StatsHandler {
	return &StatsHandler{svc: svc}
}

func (h *StatsHandler) Series(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	rng, err := domain.ParseRange(c.Query("range"))
	if err != nil {
		h.fail(c, err)
		return
	}
	pts, err := h.svc.Series(c.Request.Context(), middleware.UserID(c), id, rng)
	if err != nil {
		h.fail(c, err)
		return
	}
	out := make([]dto.SeriesPointResponse, 0, len(pts))
	for _, p := range pts {
		out = append(out, dto.SeriesPointResponse{
			Bucket: p.Bucket, Total: p.Total, Failed: p.Failed, AvgMs: p.AvgMs, MaxMs: p.MaxMs,
		})
	}
	c.JSON(http.StatusOK, out)
}

func (h *StatsHandler) Checks(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	list, err := h.svc.RecentChecks(c.Request.Context(), middleware.UserID(c), id, parseLimit(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	out := make([]dto.CheckResponse, 0, len(list))
	for _, ch := range list {
		out = append(out, dto.CheckResponse{
			ID: ch.ID, CheckedAt: ch.CheckedAt, StatusCode: ch.StatusCode,
			ResponseMs: ch.ResponseMs, IsUp: ch.IsUp, Error: ch.Error,
		})
	}
	c.JSON(http.StatusOK, out)
}

func (h *StatsHandler) Incidents(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	list, err := h.svc.Incidents(c.Request.Context(), middleware.UserID(c), id, parseLimit(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	out := make([]dto.IncidentResponse, 0, len(list))
	for _, i := range list {
		out = append(out, dto.IncidentResponse{
			ID: i.ID, StartedAt: i.StartedAt, ResolvedAt: i.ResolvedAt,
			Reason: i.Reason, DurationSec: i.DurationSec,
		})
	}
	c.JSON(http.StatusOK, out)
}

func (h *StatsHandler) UptimeReport(c *gin.Context) {
	rows, err := h.svc.UptimeReport(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	out := make([]dto.UptimeRowResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, dto.UptimeRowResponse{
			MonitorID: r.MonitorID, Name: r.Name, URL: r.URL, IsActive: r.IsActive, LastIsUp: r.LastIsUp,
			Checks24h: r.Checks24h, Uptime24h: r.Uptime24h, Uptime7d: r.Uptime7d, Uptime30d: r.Uptime30d,
			AvgResponseMs: r.AvgResponseMs, Incidents30d: r.Incidents30d,
		})
	}
	c.JSON(http.StatusOK, out)
}

func (h *StatsHandler) fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "monitor not found"})
	case errors.Is(err, domain.ErrInvalidRange):
		c.JSON(http.StatusBadRequest, gin.H{"error": "range must be one of: 24h, 7d, 30d"})
	default:
		slog.Error("stats", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

func parseLimit(c *gin.Context) int {
	n, err := strconv.Atoi(c.Query("limit"))
	if err != nil || n <= 0 {
		return 50
	}
	if n > 200 {
		return 200
	}
	return n
}

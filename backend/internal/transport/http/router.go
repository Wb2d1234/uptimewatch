package httptransport

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Wb2d1234/uptimewatch/backend/internal/config"
	"github.com/Wb2d1234/uptimewatch/backend/internal/service"
	"github.com/Wb2d1234/uptimewatch/backend/internal/transport/http/handlers"
	"github.com/Wb2d1234/uptimewatch/backend/internal/transport/http/middleware"
)

func NewRouter(cfg *config.Config, pool *pgxpool.Pool, auth *service.AuthService,
	monitors *service.MonitorService, stats *service.StatsService) *gin.Engine {

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{cfg.CORSOrigin},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:       12 * time.Hour,
	}))

	r.GET("/healthz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	authH := handlers.NewAuthHandler(auth)
	monitorH := handlers.NewMonitorHandler(monitors)
	statsH := handlers.NewStatsHandler(stats)

	api := r.Group("/api")
	{
		pub := api.Group("/auth")
		pub.POST("/register", authH.Register)
		pub.POST("/login", authH.Login)

		protected := api.Group("", middleware.JWT(auth))
		protected.GET("/auth/me", authH.Me)

		protected.GET("/monitors", monitorH.List)
		protected.POST("/monitors", monitorH.Create)
		protected.GET("/monitors/:id", monitorH.Get)
		protected.PUT("/monitors/:id", monitorH.Update)
		protected.DELETE("/monitors/:id", monitorH.Delete)

		protected.GET("/monitors/:id/series", statsH.Series)
		protected.GET("/monitors/:id/checks", statsH.Checks)
		protected.GET("/monitors/:id/incidents", statsH.Incidents)
		protected.GET("/reports/uptime", statsH.UptimeReport)
	}
	return r
}

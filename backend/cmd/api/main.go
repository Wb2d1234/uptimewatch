package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Wb2d1234/uptimewatch/backend/internal/config"
	"github.com/Wb2d1234/uptimewatch/backend/internal/platform/postgres"
	"github.com/Wb2d1234/uptimewatch/backend/internal/repository"
	"github.com/Wb2d1234/uptimewatch/backend/internal/service"
	httptransport "github.com/Wb2d1234/uptimewatch/backend/internal/transport/http"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Инициализация репозиториев
	userRepo := repository.NewUserRepo(pool)
	monitorRepo := repository.NewMonitorRepo(pool)

	// Инициализация сервисов
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTTTL)
	monitorSvc := service.NewMonitorService(monitorRepo)

	srv := &http.Server{
		Addr: cfg.HTTPAddr,
		// Передаем monitorSvc в роутер
		Handler:           httptransport.NewRouter(cfg, pool, authSvc, monitorSvc),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	slog.Info("stopped")
	return nil
}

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

	"github.com/Wb2d1234/uptimewatch/backend/internal/checker"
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
	statsSvc := service.NewStatsService(monitorRepo, repository.NewStatsRepo(pool))

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httptransport.NewRouter(cfg, pool, authSvc, monitorSvc, statsSvc),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	var checkerDone chan struct{}
	if cfg.CheckerWorkers > 0 {
		chk := checker.New(repository.NewCheckRepo(pool), checker.Config{
			Workers:       cfg.CheckerWorkers,
			Batch:         100,
			Tick:          5 * time.Second,
			ShutdownGrace: 15 * time.Second,
		})
		checkerDone = make(chan struct{})
		go func() {
			defer close(checkerDone)
			chk.Run(ctx)
		}()
	}

	var runErr error
	select {
	case runErr = <-errCh:
	case <-ctx.Done():
	}
	stop() // останавливает и воркер, если причиной был сбой сервера

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && runErr == nil {
		runErr = err
	}
	if checkerDone != nil {
		<-checkerDone
	}
	slog.Info("stopped")
	return runErr
}

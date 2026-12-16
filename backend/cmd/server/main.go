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

	"animit/backend/internal/auth"
	"animit/backend/internal/config"
	"animit/backend/internal/database"
	"animit/backend/internal/httpapi"
	"animit/backend/internal/seed"
	"animit/backend/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("load config", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool, logger); err != nil {
		logger.Error("run migrations", "error", err)
		os.Exit(1)
	}

	users := store.NewUsers(pool)
	if err := seed.EnsureAdmin(ctx, users, cfg.AdminEmail, cfg.AdminName, cfg.AdminPassword, logger); err != nil {
		logger.Error("seed admin user", "error", err)
		os.Exit(1)
	}

	tokens := auth.NewTokens(cfg.JWTSecret)
	router := httpapi.NewRouter(cfg, users, tokens, pool, logger)
	server := httpapi.Server(cfg.Addr, router)

	go func() {
		logger.Info("api listening", "addr", cfg.Addr, "env", cfg.Env)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
}

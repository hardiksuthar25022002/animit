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
	"animit/backend/internal/mail"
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

	db, err := database.Connect(cfg.DatabaseURL, logger)
	if err != nil {
		logger.Error("connect database", "error", err)
		os.Exit(1)
	}
	sqlDB, err := db.DB()
	if err != nil {
		logger.Error("get database handle", "error", err)
		os.Exit(1)
	}
	defer sqlDB.Close()

	if err := database.Migrate(db, logger); err != nil {
		logger.Error("auto migrate", "error", err)
		os.Exit(1)
	}
	if err := seed.EnsureRBACDefaults(ctx, db, logger); err != nil {
		logger.Error("seed RBAC defaults", "error", err)
		os.Exit(1)
	}

	users := store.NewUsers(db)
	roles := store.NewRoles(db)
	permissions := store.NewPermissions(db)
	resetOTPs := store.NewPasswordReset(db)
	if err := seed.EnsureAdmin(ctx, users, roles, cfg.AdminEmail, cfg.AdminName, cfg.AdminPassword, logger); err != nil {
		logger.Error("seed admin user", "error", err)
		os.Exit(1)
	}

	mailer, err := mail.New(cfg.SMTP, logger)
	if err != nil {
		logger.Error("configure smtp", "error", err)
		os.Exit(1)
	}
	if mailer.Enabled() {
		logger.Info("smtp email enabled", "host", cfg.SMTP.Host, "port", cfg.SMTP.Port, "tls", cfg.SMTP.TLS)
	} else {
		logger.Info("smtp email disabled", "hint", "set SMTP_HOST and SMTP_FROM to enable outbound email")
	}

	tokens := auth.NewTokens(cfg.JWTSecret)
	router := httpapi.NewRouter(cfg, users, roles, permissions, tokens, resetOTPs, mailer, db, logger)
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

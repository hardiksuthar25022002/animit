package httpapi

import (
	"context"
	"time"

	"animit/backend/internal/mail"
	"animit/backend/internal/store"
)

// sendWelcomeEmail notifies a newly provisioned user that an account was
// created for them. It is best-effort and never blocks or fails the request.
func (h *Handler) sendWelcomeEmail(user store.User) {
	if !h.mailer.Enabled() || !user.IsActive {
		return
	}

	appURL := h.cfg.AppURL
	name := user.Name
	email := user.Email
	logger := h.logger
	mailer := h.mailer

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		msg, err := mail.WelcomeMessage(email, name, email, appURL)
		if err != nil {
			logger.Error("build welcome email", "user_id", user.ID, "error", err)
			return
		}
		if err := mailer.Send(ctx, msg); err != nil {
			logger.Error("send welcome email", "user_id", user.ID, "error", err)
			return
		}
		logger.Info("sent welcome email", "user_id", user.ID, "email", email)
	}()
}

// sendPasswordResetOTP emails a one-time verification code. Like the welcome
// email it runs in the background and only logs delivery failures.
func (h *Handler) sendPasswordResetOTP(user store.User, code string) {
	if !h.mailer.Enabled() {
		return
	}

	appURL := h.cfg.AppURL
	name := user.Name
	email := user.Email
	logger := h.logger
	mailer := h.mailer
	expiresMinutes := int(passwordResetTTL.Minutes())

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		msg, err := mail.PasswordResetMessage(email, name, code, appURL, expiresMinutes)
		if err != nil {
			logger.Error("build password reset email", "user_id", user.ID, "error", err)
			return
		}
		if err := mailer.Send(ctx, msg); err != nil {
			logger.Error("send password reset email", "user_id", user.ID, "error", err)
			return
		}
		logger.Info("sent password reset email", "user_id", user.ID, "email", email)
	}()
}

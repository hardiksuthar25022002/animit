package seed

import (
	"context"
	"errors"
	"log/slog"

	"golang.org/x/crypto/bcrypt"

	"animit/backend/internal/store"
)

// EnsureAdmin creates the configured admin account if it does not exist yet.
// The app deliberately ships without a registration page, so this is how the
// first account is provisioned.
func EnsureAdmin(ctx context.Context, users *store.Users, email, name, password string, logger *slog.Logger) error {
	existing, err := users.ByEmail(ctx, email)
	if err == nil {
		logger.Info("admin user already exists", "email", existing.Email)
		return nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user, err := users.Create(ctx, email, name, string(hash))
	if err != nil {
		return err
	}

	logger.Info("seeded admin user", "email", user.Email, "name", user.Name)
	return nil
}

package seed

import (
	"context"
	"errors"
	"log/slog"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"animit/backend/internal/store"
)

var defaultPermissions = []store.PermissionRecord{
	{Code: "users.view", Description: "View users"},
	{Code: "users.create", Description: "Create users"},
	{Code: "users.update", Description: "Edit users, reset passwords and change active status"},
	{Code: "users.delete", Description: "Delete users"},
	{Code: "roles.view", Description: "View roles and permissions"},
	{Code: "roles.create", Description: "Create roles"},
	{Code: "roles.update", Description: "Edit roles and assign permissions"},
	{Code: "roles.delete", Description: "Delete roles"},
}

var defaultRoles = []store.RoleRecord{
	{
		ID:          "00000000-0000-0000-0000-000000000001",
		Name:        "Administrator",
		Slug:        "admin",
		Description: "Full access to users, roles and every feature.",
		IsSystem:    true,
	},
	{
		ID:          "00000000-0000-0000-0000-000000000002",
		Name:        "Member",
		Slug:        "member",
		Description: "Standard account without administrative access.",
		IsSystem:    false,
	},
}

// EnsureRBACDefaults provisions the permission catalog and built-in roles.
// The admin role always receives every permission; other roles are only
// initialised on creation so administrator customisations survive restarts.
func EnsureRBACDefaults(ctx context.Context, db *gorm.DB, logger *slog.Logger) error {
	for _, permission := range defaultPermissions {
		var existing store.PermissionRecord
		err := db.WithContext(ctx).Where("code = ?", permission.Code).First(&existing).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			record := store.PermissionRecord{
				Code:        permission.Code,
				Description: permission.Description,
			}
			if err := db.WithContext(ctx).Create(&record).Error; err != nil {
				return err
			}
			logger.Info("seeded permission", "code", permission.Code)
		case err != nil:
			return err
		case existing.Description != permission.Description:
			if err := db.WithContext(ctx).
				Model(&store.PermissionRecord{}).
				Where("code = ?", permission.Code).
				Update("description", permission.Description).Error; err != nil {
				return err
			}
		}
	}

	for _, role := range defaultRoles {
		var existing store.RoleRecord
		err := db.WithContext(ctx).Where("slug = ?", role.Slug).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			existing = store.RoleRecord{
				ID:          role.ID,
				Name:        role.Name,
				Slug:        role.Slug,
				Description: role.Description,
				IsSystem:    role.IsSystem,
			}
			if err := db.WithContext(ctx).Create(&existing).Error; err != nil {
				return err
			}
			logger.Info("seeded role", "slug", role.Slug)
		} else if err != nil {
			return err
		}

		if role.Slug == "admin" {
			var permissions []store.PermissionRecord
			if err := db.WithContext(ctx).Order("code ASC").Find(&permissions).Error; err != nil {
				return err
			}
			if err := db.WithContext(ctx).Model(&existing).
				Association("Permissions").Replace(permissions); err != nil {
				return err
			}
		}
	}

	return nil
}

// EnsureAdmin creates the configured admin account if it does not exist yet.
// The app deliberately ships without a public registration page, so this is
// how the first administrator is provisioned.
func EnsureAdmin(
	ctx context.Context,
	users *store.Users,
	roles *store.Roles,
	email, name, password string,
	logger *slog.Logger,
) error {
	existing, err := users.ByEmail(ctx, email)
	if err == nil {
		logger.Info("admin user already exists", "email", existing.Email, "role", existing.Role.Slug)
		return nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return err
	}

	adminRole, err := roles.BySlug(ctx, "admin")
	if err != nil {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user, err := users.Create(ctx, store.CreateUserParams{
		Name:         name,
		Email:        email,
		PasswordHash: string(hash),
		RoleID:       adminRole.ID,
		IsActive:     true,
	})
	if err != nil {
		return err
	}

	logger.Info("seeded admin user", "email", user.Email, "name", user.Name, "role", adminRole.Slug)
	return nil
}

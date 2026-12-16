package store

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrConflict  = errors.New("conflict")
	ErrRoleInUse = errors.New("role is assigned to users")
)

// IsUniqueViolation reports whether err is a Postgres unique constraint error.
func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// IsForeignKeyViolation reports whether err is a Postgres FK constraint error.
func IsForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

type RoleRef struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	IsSystem bool   `json:"isSystem"`
}

type User struct {
	ID                 string    `json:"id"`
	Email              string    `json:"email"`
	Name               string    `json:"name"`
	Role               RoleRef   `json:"role"`
	Permissions        []string  `json:"permissions"`
	DirectPermissions  []string  `json:"directPermissions"`
	IsActive           bool      `json:"isActive"`
	MustChangePassword bool      `json:"mustChangePassword"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
	PasswordHash       string    `json:"-"`
}

type CreateUserParams struct {
	Name               string
	Email              string
	PasswordHash       string
	RoleID             string
	IsActive           bool
	MustChangePassword bool
	DirectPermissions  []string
}

type UpdateUserParams struct {
	Name               string
	Email              string
	RoleID             string
	IsActive           bool
	MustChangePassword bool
	PasswordHash       *string   // nil keeps the current password
	DirectPermissions  *[]string // nil keeps the current direct permissions
}

type Users struct {
	db *gorm.DB
}

func NewUsers(db *gorm.DB) *Users {
	return &Users{db: db}
}

// allPermissionCodes returns the full permission catalog, sorted. It is used
// for the administrator role, which implicitly has every permission.
func allPermissionCodes(ctx context.Context, db *gorm.DB) ([]string, error) {
	codes := make([]string, 0)
	if err := db.WithContext(ctx).
		Model(&PermissionRecord{}).
		Order("code ASC").
		Pluck("code", &codes).Error; err != nil {
		return nil, fmt.Errorf("load permission catalog: %w", err)
	}
	return codes, nil
}

// permissionsForRole resolves a role's effective permission codes. For the
// built-in admin role this is always the full catalog.
func permissionsForRole(ctx context.Context, db *gorm.DB, role RoleRecord) ([]string, error) {
	if role.Slug == "admin" {
		return allPermissionCodes(ctx, db)
	}
	codes := make([]string, 0, len(role.Permissions))
	for _, permission := range role.Permissions {
		codes = append(codes, permission.Code)
	}
	sort.Strings(codes)
	return codes, nil
}

func directPermissionCodes(rec UserRecord) []string {
	codes := make([]string, 0, len(rec.DirectPermissions))
	for _, permission := range rec.DirectPermissions {
		codes = append(codes, permission.Code)
	}
	sort.Strings(codes)
	return codes
}

func unionPermissionCodes(roleCodes, directCodes []string) []string {
	set := make(map[string]struct{}, len(roleCodes)+len(directCodes))
	for _, code := range roleCodes {
		set[code] = struct{}{}
	}
	for _, code := range directCodes {
		set[code] = struct{}{}
	}
	merged := make([]string, 0, len(set))
	for code := range set {
		merged = append(merged, code)
	}
	sort.Strings(merged)
	return merged
}

func toUser(rec UserRecord, permissions, directPermissions []string) User {
	return User{
		ID:    rec.ID,
		Email: rec.Email,
		Name:  rec.Name,
		Role: RoleRef{
			ID:       rec.Role.ID,
			Name:     rec.Role.Name,
			Slug:     rec.Role.Slug,
			IsSystem: rec.Role.IsSystem,
		},
		Permissions:        permissions,
		DirectPermissions:  directPermissions,
		IsActive:           rec.IsActive,
		MustChangePassword: rec.MustChangePassword,
		CreatedAt:          rec.CreatedAt,
		UpdatedAt:          rec.UpdatedAt,
		PasswordHash:       rec.PasswordHash,
	}
}

func (u *Users) hydrate(ctx context.Context, rec UserRecord) (User, error) {
	rolePermissions, err := permissionsForRole(ctx, u.db, rec.Role)
	if err != nil {
		return User{}, err
	}
	directPermissions := directPermissionCodes(rec)
	return toUser(rec, unionPermissionCodes(rolePermissions, directPermissions), directPermissions), nil
}

func (u *Users) ByEmail(ctx context.Context, email string) (User, error) {
	var rec UserRecord
	err := u.db.WithContext(ctx).
		Preload("Role.Permissions").
		Preload("DirectPermissions").
		Where("email = ?", email).
		First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("find user by email: %w", err)
	}
	return u.hydrate(ctx, rec)
}

func (u *Users) ByID(ctx context.Context, id string) (User, error) {
	var rec UserRecord
	err := u.db.WithContext(ctx).
		Preload("Role.Permissions").
		Preload("DirectPermissions").
		Where("id = ?", id).
		First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("find user by id: %w", err)
	}
	return u.hydrate(ctx, rec)
}

func (u *Users) List(ctx context.Context) ([]User, error) {
	var recs []UserRecord
	if err := u.db.WithContext(ctx).
		Preload("Role.Permissions").
		Preload("DirectPermissions").
		Order("created_at DESC").
		Order("email ASC").
		Find(&recs).Error; err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	// The admin role bypasses the join table, so load the catalog once.
	allCodes, err := allPermissionCodes(ctx, u.db)
	if err != nil {
		return nil, err
	}

	users := make([]User, 0, len(recs))
	for _, rec := range recs {
		var roleCodes []string
		if rec.Role.Slug == "admin" {
			roleCodes = allCodes
		} else {
			roleCodes = make([]string, 0, len(rec.Role.Permissions))
			for _, permission := range rec.Role.Permissions {
				roleCodes = append(roleCodes, permission.Code)
			}
		}
		directPermissions := directPermissionCodes(rec)
		permissions := unionPermissionCodes(roleCodes, directPermissions)
		users = append(users, toUser(rec, permissions, directPermissions))
	}
	return users, nil
}

func loadPermissionRecords(ctx context.Context, tx *gorm.DB, codes []string) ([]PermissionRecord, error) {
	if len(codes) == 0 {
		return nil, nil
	}
	var permissions []PermissionRecord
	if err := tx.WithContext(ctx).Where("code IN ?", codes).Find(&permissions).Error; err != nil {
		return nil, fmt.Errorf("load permissions: %w", err)
	}
	return permissions, nil
}

// Create inserts a user. It is used by both the admin seeder and the user
// management API (the app has no public self-registration).
func (u *Users) Create(ctx context.Context, params CreateUserParams) (User, error) {
	var id string
	err := u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		rec := UserRecord{
			ID:                 uuid.NewString(),
			Email:              params.Email,
			Name:               params.Name,
			PasswordHash:       params.PasswordHash,
			RoleID:             params.RoleID,
			IsActive:           params.IsActive,
			MustChangePassword: params.MustChangePassword,
		}
		if err := tx.WithContext(ctx).Create(&rec).Error; err != nil {
			return fmt.Errorf("create user: %w", err)
		}

		if len(params.DirectPermissions) > 0 {
			permissions, err := loadPermissionRecords(ctx, tx, params.DirectPermissions)
			if err != nil {
				return err
			}
			if err := tx.WithContext(ctx).Model(&rec).
				Association("DirectPermissions").Replace(permissions); err != nil {
				return fmt.Errorf("assign direct permissions: %w", err)
			}
		}

		id = rec.ID
		return nil
	})
	if err != nil {
		return User{}, err
	}
	return u.ByID(ctx, id)
}

func (u *Users) Update(ctx context.Context, id string, params UpdateUserParams) (User, error) {
	err := u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rec UserRecord
		if err := tx.WithContext(ctx).Where("id = ?", id).First(&rec).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return fmt.Errorf("find user for update: %w", err)
		}

		updates := map[string]any{
			"name":                 params.Name,
			"email":                params.Email,
			"role_id":              params.RoleID,
			"is_active":            params.IsActive,
			"must_change_password": params.MustChangePassword,
			"updated_at":           time.Now(),
		}
		if params.PasswordHash != nil {
			updates["password_hash"] = *params.PasswordHash
		}

		if err := tx.WithContext(ctx).Model(&UserRecord{}).
			Where("id = ?", id).Updates(updates).Error; err != nil {
			return fmt.Errorf("update user: %w", err)
		}

		if params.DirectPermissions != nil {
			permissions, err := loadPermissionRecords(ctx, tx, *params.DirectPermissions)
			if err != nil {
				return err
			}
			association := tx.WithContext(ctx).Model(&rec).Association("DirectPermissions")
			if len(permissions) == 0 {
				if err := association.Clear(); err != nil {
					return fmt.Errorf("clear direct permissions: %w", err)
				}
			} else if err := association.Replace(permissions); err != nil {
				return fmt.Errorf("replace direct permissions: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return User{}, ErrNotFound
		}
		return User{}, err
	}
	return u.ByID(ctx, id)
}

// SetPassword updates a user's password hash and first-login change flag.
func (u *Users) SetPassword(ctx context.Context, id, passwordHash string, mustChange bool) error {
	result := u.db.WithContext(ctx).
		Model(&UserRecord{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"password_hash":        passwordHash,
			"must_change_password": mustChange,
			"updated_at":           time.Now(),
		})
	if result.Error != nil {
		return fmt.Errorf("set password: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (u *Users) Delete(ctx context.Context, id string) error {
	err := u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rec UserRecord
		if err := tx.WithContext(ctx).Where("id = ?", id).First(&rec).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return fmt.Errorf("find user for delete: %w", err)
		}
		if err := tx.WithContext(ctx).Where("user_id = ?", id).
			Delete(&PasswordResetOTPRecord{}).Error; err != nil {
			return fmt.Errorf("delete password reset codes: %w", err)
		}
		if err := tx.WithContext(ctx).Model(&rec).
			Association("DirectPermissions").Clear(); err != nil {
			return fmt.Errorf("clear direct permissions: %w", err)
		}
		if err := tx.WithContext(ctx).Delete(&rec).Error; err != nil {
			return fmt.Errorf("delete user: %w", err)
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

// CountOtherActiveAdmins returns how many active administrators exist besides
// excludeID. It guards against locking the workspace out of admin access.
func (u *Users) CountOtherActiveAdmins(ctx context.Context, excludeID string) (int, error) {
	var count int64
	err := u.db.WithContext(ctx).
		Model(&UserRecord{}).
		Joins("JOIN roles ON roles.id = users.role_id").
		Where("roles.slug = ? AND users.is_active = ? AND users.id <> ?", "admin", true, excludeID).
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("count active admins: %w", err)
	}
	return int(count), nil
}

// HasPermission checks whether a user is granted a permission. Administrators
// implicitly have every permission.
func HasPermission(user User, code string) bool {
	if user.Role.Slug == "admin" {
		return true
	}
	for _, permission := range user.Permissions {
		if permission == code {
			return true
		}
	}
	return false
}

// Slugify converts a role name to a URL-safe slug.
func Slugify(value string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

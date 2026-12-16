package store

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Permission struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type Permissions struct {
	db *gorm.DB
}

func NewPermissions(db *gorm.DB) *Permissions {
	return &Permissions{db: db}
}

func (p *Permissions) List(ctx context.Context) ([]Permission, error) {
	var recs []PermissionRecord
	if err := p.db.WithContext(ctx).Order("code ASC").Find(&recs).Error; err != nil {
		return nil, fmt.Errorf("list permissions: %w", err)
	}

	permissions := make([]Permission, 0, len(recs))
	for _, rec := range recs {
		permissions = append(permissions, Permission{Code: rec.Code, Description: rec.Description})
	}
	return permissions, nil
}

type Role struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	IsSystem    bool      `json:"isSystem"`
	Permissions []string  `json:"permissions"`
	UserCount   int       `json:"userCount"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Roles struct {
	db *gorm.DB
}

func NewRoles(db *gorm.DB) *Roles {
	return &Roles{db: db}
}

func (r *Roles) toRole(ctx context.Context, rec RoleRecord) (Role, error) {
	permissions, err := permissionsForRole(ctx, r.db, rec)
	if err != nil {
		return Role{}, err
	}

	var userCount int64
	if err := r.db.WithContext(ctx).
		Model(&UserRecord{}).
		Where("role_id = ?", rec.ID).
		Count(&userCount).Error; err != nil {
		return Role{}, fmt.Errorf("count role users: %w", err)
	}

	return Role{
		ID:          rec.ID,
		Name:        rec.Name,
		Slug:        rec.Slug,
		Description: rec.Description,
		IsSystem:    rec.IsSystem,
		Permissions: permissions,
		UserCount:   int(userCount),
		CreatedAt:   rec.CreatedAt,
		UpdatedAt:   rec.UpdatedAt,
	}, nil
}

func (r *Roles) List(ctx context.Context) ([]Role, error) {
	var recs []RoleRecord
	if err := r.db.WithContext(ctx).
		Preload("Permissions").
		Order("is_system DESC").
		Order("name ASC").
		Find(&recs).Error; err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}

	var counts []struct {
		RoleID string
		Count  int64
	}
	if err := r.db.WithContext(ctx).
		Model(&UserRecord{}).
		Select("role_id, count(*) AS count").
		Group("role_id").
		Scan(&counts).Error; err != nil {
		return nil, fmt.Errorf("count users per role: %w", err)
	}
	countByRole := make(map[string]int64, len(counts))
	for _, row := range counts {
		countByRole[row.RoleID] = row.Count
	}

	// The admin role bypasses the join table, so load the catalog once.
	var allCodes []string
	for _, rec := range recs {
		if rec.Slug == "admin" {
			codes, err := allPermissionCodes(ctx, r.db)
			if err != nil {
				return nil, err
			}
			allCodes = codes
			break
		}
	}

	roles := make([]Role, 0, len(recs))
	for _, rec := range recs {
		var permissions []string
		if rec.Slug == "admin" {
			permissions = allCodes
		} else {
			permissions = make([]string, 0, len(rec.Permissions))
			for _, permission := range rec.Permissions {
				permissions = append(permissions, permission.Code)
			}
			sort.Strings(permissions)
		}
		roles = append(roles, Role{
			ID:          rec.ID,
			Name:        rec.Name,
			Slug:        rec.Slug,
			Description: rec.Description,
			IsSystem:    rec.IsSystem,
			Permissions: permissions,
			UserCount:   int(countByRole[rec.ID]),
			CreatedAt:   rec.CreatedAt,
			UpdatedAt:   rec.UpdatedAt,
		})
	}
	return roles, nil
}

func (r *Roles) ByID(ctx context.Context, id string) (Role, error) {
	var rec RoleRecord
	err := r.db.WithContext(ctx).Preload("Permissions").Where("id = ?", id).First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Role{}, ErrNotFound
	}
	if err != nil {
		return Role{}, fmt.Errorf("find role by id: %w", err)
	}
	return r.toRole(ctx, rec)
}

func (r *Roles) BySlug(ctx context.Context, slug string) (Role, error) {
	var rec RoleRecord
	err := r.db.WithContext(ctx).Preload("Permissions").Where("slug = ?", slug).First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Role{}, ErrNotFound
	}
	if err != nil {
		return Role{}, fmt.Errorf("find role by slug: %w", err)
	}
	return r.toRole(ctx, rec)
}

func (r *Roles) loadPermissions(ctx context.Context, tx *gorm.DB, codes []string) ([]PermissionRecord, error) {
	if len(codes) == 0 {
		return nil, nil
	}
	var permissions []PermissionRecord
	if err := tx.WithContext(ctx).Where("code IN ?", codes).Find(&permissions).Error; err != nil {
		return nil, fmt.Errorf("load permissions: %w", err)
	}
	return permissions, nil
}

func (r *Roles) Create(ctx context.Context, name, slug, description string, permissions []string) (Role, error) {
	var id string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		rec := RoleRecord{
			ID:          uuid.NewString(),
			Name:        name,
			Slug:        slug,
			Description: description,
		}
		if err := tx.WithContext(ctx).Create(&rec).Error; err != nil {
			return fmt.Errorf("create role: %w", err)
		}

		perms, err := r.loadPermissions(ctx, tx, permissions)
		if err != nil {
			return err
		}
		if len(perms) > 0 {
			if err := tx.WithContext(ctx).Model(&rec).Association("Permissions").Replace(perms); err != nil {
				return fmt.Errorf("assign permissions: %w", err)
			}
		}

		id = rec.ID
		return nil
	})
	if err != nil {
		return Role{}, err
	}
	return r.ByID(ctx, id)
}

func (r *Roles) Update(ctx context.Context, id, name, description string, permissions []string) (Role, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rec RoleRecord
		if err := tx.WithContext(ctx).Where("id = ?", id).First(&rec).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return fmt.Errorf("find role for update: %w", err)
		}

		if err := tx.WithContext(ctx).Model(&RoleRecord{}).
			Where("id = ?", id).
			Updates(map[string]any{
				"name":        name,
				"description": description,
				"updated_at":  time.Now(),
			}).Error; err != nil {
			return fmt.Errorf("update role: %w", err)
		}

		perms, err := r.loadPermissions(ctx, tx, permissions)
		if err != nil {
			return err
		}
		association := tx.WithContext(ctx).Model(&rec).Association("Permissions")
		if len(perms) == 0 {
			if err := association.Clear(); err != nil {
				return fmt.Errorf("clear role permissions: %w", err)
			}
		} else if err := association.Replace(perms); err != nil {
			return fmt.Errorf("replace role permissions: %w", err)
		}
		return nil
	})
	if err != nil {
		return Role{}, err
	}
	return r.ByID(ctx, id)
}

func (r *Roles) Delete(ctx context.Context, id string) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rec RoleRecord
		if err := tx.WithContext(ctx).Where("id = ?", id).First(&rec).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return fmt.Errorf("find role for delete: %w", err)
		}

		if err := tx.WithContext(ctx).Model(&rec).Association("Permissions").Clear(); err != nil {
			return fmt.Errorf("clear role permissions: %w", err)
		}
		if err := tx.WithContext(ctx).Delete(&rec).Error; err != nil {
			return fmt.Errorf("delete role: %w", err)
		}
		return nil
	})
	if err != nil {
		if IsForeignKeyViolation(err) {
			return ErrRoleInUse
		}
		return err
	}
	return nil
}

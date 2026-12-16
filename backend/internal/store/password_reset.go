package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PasswordResetOTP struct {
	ID        string
	UserID    string
	CodeHash  string
	ExpiresAt time.Time
	Attempts  int
	CreatedAt time.Time
}

type PasswordReset struct {
	db *gorm.DB
}

func NewPasswordReset(db *gorm.DB) *PasswordReset {
	return &PasswordReset{db: db}
}

// Create replaces any existing reset code for the user with a new one.
func (p *PasswordReset) Create(ctx context.Context, userID, codeHash string, expiresAt time.Time) error {
	return p.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).
			Delete(&PasswordResetOTPRecord{}).Error; err != nil {
			return fmt.Errorf("clear password reset codes: %w", err)
		}
		rec := PasswordResetOTPRecord{
			ID:        uuid.NewString(),
			UserID:    userID,
			CodeHash:  codeHash,
			ExpiresAt: expiresAt,
		}
		if err := tx.Create(&rec).Error; err != nil {
			return fmt.Errorf("create password reset code: %w", err)
		}
		return nil
	})
}

func (p *PasswordReset) ByUserID(ctx context.Context, userID string) (PasswordResetOTP, error) {
	var rec PasswordResetOTPRecord
	err := p.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return PasswordResetOTP{}, ErrNotFound
	}
	if err != nil {
		return PasswordResetOTP{}, fmt.Errorf("find password reset code: %w", err)
	}
	return PasswordResetOTP{
		ID:        rec.ID,
		UserID:    rec.UserID,
		CodeHash:  rec.CodeHash,
		ExpiresAt: rec.ExpiresAt,
		Attempts:  rec.Attempts,
		CreatedAt: rec.CreatedAt,
	}, nil
}

func (p *PasswordReset) IncrementAttempts(ctx context.Context, id string) error {
	if err := p.db.WithContext(ctx).
		Model(&PasswordResetOTPRecord{}).
		Where("id = ?", id).
		UpdateColumn("attempts", gorm.Expr("attempts + 1")).Error; err != nil {
		return fmt.Errorf("increment reset attempts: %w", err)
	}
	return nil
}

func (p *PasswordReset) DeleteByUserID(ctx context.Context, userID string) error {
	if err := p.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Delete(&PasswordResetOTPRecord{}).Error; err != nil {
		return fmt.Errorf("delete password reset code: %w", err)
	}
	return nil
}

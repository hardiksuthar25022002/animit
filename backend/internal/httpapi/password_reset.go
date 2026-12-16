package httpapi

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"animit/backend/internal/store"
)

const (
	passwordResetTTL         = 10 * time.Minute
	passwordResetMaxAttempts = 5
)

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

type resetPasswordRequest struct {
	Email       string `json:"email"`
	OTP         string `json:"otp"`
	NewPassword string `json:"newPassword"`
}

func generateOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", fmt.Errorf("generate otp: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	if !h.mailer.Enabled() {
		fail(c, http.StatusServiceUnavailable, "email_unavailable", "Password reset email is not available right now.")
		return
	}

	var req forgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "Enter your email address.")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !validEmail(email) {
		fail(c, http.StatusBadRequest, "invalid_request", "Enter a valid email address.")
		return
	}

	genericOK := func() {
		c.JSON(http.StatusOK, gin.H{
			"message": "If an account exists for that email, we sent a 6-digit verification code.",
		})
	}

	// Per-email throttle silently pretends success to avoid account enumeration.
	if ok, _ := h.emailResetLimiter.allow(email); !ok {
		genericOK()
		return
	}

	// Always generate and hash a code so unknown emails take similar time.
	code, err := generateOTP()
	if err != nil {
		h.logger.Error("generate reset otp", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Something went wrong. Please try again.")
		return
	}
	codeHash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	if err != nil {
		h.logger.Error("hash reset otp", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Something went wrong. Please try again.")
		return
	}

	user, err := h.users.ByEmail(c.Request.Context(), email)
	if errors.Is(err, store.ErrNotFound) {
		genericOK()
		return
	}
	if err != nil {
		h.logger.Error("lookup user for password reset", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Something went wrong. Please try again.")
		return
	}
	if !user.IsActive {
		genericOK()
		return
	}

	if err := h.resetOTPs.Create(c.Request.Context(), user.ID, string(codeHash), time.Now().Add(passwordResetTTL)); err != nil {
		h.logger.Error("store password reset code", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Something went wrong. Please try again.")
		return
	}

	h.sendPasswordResetOTP(user, code)
	genericOK()
}

func (h *Handler) ResetPassword(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	var req resetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "Enter your email, verification code and new password.")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	otp := strings.TrimSpace(req.OTP)
	if !validEmail(email) {
		fail(c, http.StatusBadRequest, "invalid_request", "Enter a valid email address.")
		return
	}
	if len(otp) != 6 {
		fail(c, http.StatusBadRequest, "invalid_code", "Enter the 6-digit verification code.")
		return
	}
	if msg := validatePassword(req.NewPassword); msg != "" {
		fail(c, http.StatusBadRequest, "invalid_request", msg)
		return
	}

	invalidCode := func() {
		fail(c, http.StatusBadRequest, "invalid_code", "Invalid or expired verification code.")
	}

	ctx := c.Request.Context()
	user, err := h.users.ByEmail(ctx, email)
	if errors.Is(err, store.ErrNotFound) {
		invalidCode()
		return
	}
	if err != nil {
		h.logger.Error("lookup user for password reset", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Something went wrong. Please try again.")
		return
	}
	if !user.IsActive {
		invalidCode()
		return
	}

	record, err := h.resetOTPs.ByUserID(ctx, user.ID)
	if errors.Is(err, store.ErrNotFound) {
		invalidCode()
		return
	}
	if err != nil {
		h.logger.Error("load password reset code", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Something went wrong. Please try again.")
		return
	}
	if time.Now().After(record.ExpiresAt) {
		_ = h.resetOTPs.DeleteByUserID(ctx, user.ID)
		invalidCode()
		return
	}
	if record.Attempts >= passwordResetMaxAttempts {
		_ = h.resetOTPs.DeleteByUserID(ctx, user.ID)
		fail(c, http.StatusTooManyRequests, "too_many_attempts", "Too many incorrect attempts. Request a new verification code.")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(record.CodeHash), []byte(otp)); err != nil {
		if err := h.resetOTPs.IncrementAttempts(ctx, record.ID); err != nil {
			h.logger.Error("increment reset attempts", "error", err)
		}
		fail(c, http.StatusBadRequest, "invalid_code", "Incorrect verification code.")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		h.logger.Error("hash new password", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not reset the password.")
		return
	}
	if err := h.users.SetPassword(ctx, user.ID, string(hash), false); err != nil {
		h.logger.Error("update password", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not reset the password.")
		return
	}
	if err := h.resetOTPs.DeleteByUserID(ctx, user.ID); err != nil {
		h.logger.Error("delete password reset code", "error", err)
	}

	h.logger.Info("password reset completed", "user_id", user.ID)
	c.Status(http.StatusNoContent)
}

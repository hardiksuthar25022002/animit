package httpapi

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"animit/backend/internal/store"
)

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (h *Handler) ChangePassword(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthorized", "You are not signed in.")
		return
	}

	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "Enter your current and new password.")
		return
	}
	if req.CurrentPassword == "" {
		fail(c, http.StatusBadRequest, "invalid_request", "Enter your current password.")
		return
	}
	if msg := validatePassword(req.NewPassword); msg != "" {
		fail(c, http.StatusBadRequest, "invalid_request", msg)
		return
	}
	if req.NewPassword == req.CurrentPassword {
		fail(c, http.StatusBadRequest, "invalid_request", "Choose a password different from your current password.")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		fail(c, http.StatusBadRequest, "invalid_current_password", "Your current password is incorrect.")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		h.logger.Error("hash new password", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not change the password.")
		return
	}
	if err := h.users.SetPassword(c.Request.Context(), user.ID, string(hash), false); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			fail(c, http.StatusUnauthorized, "unauthorized", "You are not signed in.")
			return
		}
		h.logger.Error("update password", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not change the password.")
		return
	}

	updated, err := h.users.ByID(c.Request.Context(), user.ID)
	if err != nil {
		h.logger.Error("reload user after password change", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not load the updated account.")
		return
	}
	c.JSON(http.StatusOK, userResponse{User: updated})
}

// RequirePasswordChanged blocks access to the rest of the API until a user
// with a temporary password picks a new one.
func (h *Handler) RequirePasswordChanged() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := currentUser(c)
		if !ok {
			fail(c, http.StatusUnauthorized, "unauthorized", "You are not signed in.")
			return
		}
		if user.MustChangePassword {
			fail(c, http.StatusForbidden, "password_change_required", "You must change your password before continuing.")
			return
		}
		c.Next()
	}
}

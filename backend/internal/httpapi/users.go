package httpapi

import (
	"errors"
	"net/http"
	"regexp"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"animit/backend/internal/store"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func validUUID(value string) bool {
	return uuidPattern.MatchString(value)
}

func validateName(value string) (string, string) {
	name := strings.TrimSpace(value)
	if name == "" {
		return "", "Name is required."
	}
	if len([]rune(name)) > 100 {
		return "", "Name must be 100 characters or fewer."
	}
	return name, ""
}

func validatePassword(password string) string {
	if len(password) < 8 {
		return "Password must be at least 8 characters."
	}
	if len([]byte(password)) > 72 {
		return "Password must be 72 bytes or fewer."
	}
	return ""
}

// canAssignRole prevents privilege escalation: non-administrators may only
// assign roles whose permissions are a subset of their own.
func canAssignRole(actor store.User, role store.Role) bool {
	if actor.Role.Slug == "admin" {
		return true
	}
	if role.Slug == "admin" || role.IsSystem {
		return false
	}
	for _, code := range role.Permissions {
		if !store.HasPermission(actor, code) {
			return false
		}
	}
	return true
}

// canManageUser prevents a non-admin from editing, resetting the password of
// or deleting an account that holds permissions they do not have.
func canManageUser(actor, target store.User) bool {
	if actor.Role.Slug == "admin" {
		return true
	}
	if target.Role.Slug == "admin" {
		return false
	}
	for _, code := range target.Permissions {
		if !store.HasPermission(actor, code) {
			return false
		}
	}
	return true
}

// canGrantPermissions prevents privilege escalation through direct user
// permissions: non-administrators may only grant permissions they already hold.
func canGrantPermissions(actor store.User, codes []string) bool {
	if actor.Role.Slug == "admin" {
		return true
	}
	for _, code := range codes {
		if !store.HasPermission(actor, code) {
			return false
		}
	}
	return true
}

func normalizePermissionCodes(codes []string) []string {
	seen := make(map[string]struct{}, len(codes))
	normalized := make([]string, 0, len(codes))
	for _, raw := range codes {
		code := strings.TrimSpace(raw)
		if code == "" {
			continue
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		normalized = append(normalized, code)
	}
	sort.Strings(normalized)
	return normalized
}

// validatePermissionCodes checks every requested permission against the
// catalog. It writes the error response itself and returns false on failure.
func (h *Handler) validatePermissionCodes(c *gin.Context, codes []string) bool {
	if len(codes) == 0 {
		return true
	}
	catalog, err := h.permissions.List(c.Request.Context())
	if err != nil {
		h.logger.Error("list permissions", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not verify the selected permissions.")
		return false
	}
	valid := make(map[string]struct{}, len(catalog))
	for _, permission := range catalog {
		valid[permission.Code] = struct{}{}
	}
	for _, code := range codes {
		if _, ok := valid[code]; !ok {
			fail(c, http.StatusBadRequest, "invalid_request", "One or more selected permissions do not exist.")
			return false
		}
	}
	return true
}

type createUserRequest struct {
	Name               string   `json:"name"`
	Email              string   `json:"email"`
	Password           string   `json:"password"`
	RoleID             string   `json:"roleId"`
	IsActive           *bool    `json:"isActive"`
	MustChangePassword *bool    `json:"mustChangePassword"`
	DirectPermissions  []string `json:"directPermissions"`
}

type updateUserRequest struct {
	Name               *string   `json:"name"`
	Email              *string   `json:"email"`
	Password           *string   `json:"password"`
	RoleID             *string   `json:"roleId"`
	IsActive           *bool     `json:"isActive"`
	MustChangePassword *bool     `json:"mustChangePassword"`
	DirectPermissions  *[]string `json:"directPermissions"`
}

func (h *Handler) ListUsers(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	users, err := h.users.List(c.Request.Context())
	if err != nil {
		h.logger.Error("list users", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not load users.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

func (h *Handler) CreateUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "Enter valid user details.")
		return
	}

	name, msg := validateName(req.Name)
	if msg != "" {
		fail(c, http.StatusBadRequest, "invalid_request", msg)
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !validEmail(email) {
		fail(c, http.StatusBadRequest, "invalid_request", "Enter a valid email address.")
		return
	}
	if msg := validatePassword(req.Password); msg != "" {
		fail(c, http.StatusBadRequest, "invalid_request", msg)
		return
	}
	if !validUUID(req.RoleID) {
		fail(c, http.StatusBadRequest, "invalid_request", "Select a role for this user.")
		return
	}
	selectedRole, err := h.roles.ByID(c.Request.Context(), req.RoleID)
	if errors.Is(err, store.ErrNotFound) {
		fail(c, http.StatusBadRequest, "invalid_request", "The selected role does not exist.")
		return
	}
	if err != nil {
		h.logger.Error("lookup role", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not verify the selected role.")
		return
	}

	actor, _ := currentUser(c)
	if !canAssignRole(actor, selectedRole) {
		fail(c, http.StatusForbidden, "forbidden", "You cannot assign a role with permissions you do not have.")
		return
	}

	directPermissions := normalizePermissionCodes(req.DirectPermissions)
	if !h.validatePermissionCodes(c, directPermissions) {
		return
	}
	if !canGrantPermissions(actor, directPermissions) {
		fail(c, http.StatusForbidden, "forbidden", "You cannot grant permissions you do not have.")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		h.logger.Error("hash password", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not create the user.")
		return
	}

	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	// Newly invited users must replace the temporary password on first sign-in.
	mustChangePassword := true
	if req.MustChangePassword != nil {
		mustChangePassword = *req.MustChangePassword
	}

	user, err := h.users.Create(c.Request.Context(), store.CreateUserParams{
		Name:               name,
		Email:              email,
		PasswordHash:       string(hash),
		RoleID:             req.RoleID,
		IsActive:           active,
		MustChangePassword: mustChangePassword,
		DirectPermissions:  directPermissions,
	})
	if err != nil {
		if store.IsUniqueViolation(err) {
			fail(c, http.StatusConflict, "email_in_use", "A user with this email already exists.")
			return
		}
		h.logger.Error("create user", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not create the user.")
		return
	}

	h.sendWelcomeEmail(user)
	c.JSON(http.StatusCreated, gin.H{"user": user})
}

func (h *Handler) UpdateUser(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")
	if !validUUID(id) {
		fail(c, http.StatusNotFound, "not_found", "User not found.")
		return
	}

	target, err := h.users.ByID(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		fail(c, http.StatusNotFound, "not_found", "User not found.")
		return
	}
	if err != nil {
		h.logger.Error("lookup user", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not load the user.")
		return
	}

	actor, _ := currentUser(c)
	if !canManageUser(actor, target) {
		fail(c, http.StatusForbidden, "forbidden", "You cannot manage this user because they have permissions you do not have.")
		return
	}

	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "Enter valid user details.")
		return
	}

	// Merge the patch onto the current record.
	name := target.Name
	if req.Name != nil {
		validated, msg := validateName(*req.Name)
		if msg != "" {
			fail(c, http.StatusBadRequest, "invalid_request", msg)
			return
		}
		name = validated
	}

	email := target.Email
	if req.Email != nil {
		email = strings.ToLower(strings.TrimSpace(*req.Email))
		if !validEmail(email) {
			fail(c, http.StatusBadRequest, "invalid_request", "Enter a valid email address.")
			return
		}
	}

	role := target.Role
	if req.RoleID != nil && *req.RoleID != target.Role.ID {
		if !validUUID(*req.RoleID) {
			fail(c, http.StatusBadRequest, "invalid_request", "Select a valid role.")
			return
		}
		selected, err := h.roles.ByID(ctx, *req.RoleID)
		if errors.Is(err, store.ErrNotFound) {
			fail(c, http.StatusBadRequest, "invalid_request", "The selected role does not exist.")
			return
		}
		if err != nil {
			h.logger.Error("lookup role", "error", err)
			fail(c, http.StatusInternalServerError, "internal_error", "Could not verify the selected role.")
			return
		}
		role = store.RoleRef{ID: selected.ID, Name: selected.Name, Slug: selected.Slug, IsSystem: selected.IsSystem}
		if !canAssignRole(actor, selected) {
			fail(c, http.StatusForbidden, "forbidden", "You cannot assign a role with permissions you do not have.")
			return
		}
	}

	active := target.IsActive
	if req.IsActive != nil {
		active = *req.IsActive
	}

	mustChangePassword := target.MustChangePassword
	if req.MustChangePassword != nil {
		mustChangePassword = *req.MustChangePassword
	}
	if req.Password != nil && *req.Password != "" && target.ID != actor.ID {
		mustChangePassword = true
	}

	var directPermissions *[]string
	if req.DirectPermissions != nil {
		normalized := normalizePermissionCodes(*req.DirectPermissions)
		if !h.validatePermissionCodes(c, normalized) {
			return
		}
		if !canGrantPermissions(actor, normalized) {
			fail(c, http.StatusForbidden, "forbidden", "You cannot grant permissions you do not have.")
			return
		}
		directPermissions = &normalized
	}

	var passwordHash *string
	if req.Password != nil && *req.Password != "" {
		if msg := validatePassword(*req.Password); msg != "" {
			fail(c, http.StatusBadRequest, "invalid_request", msg)
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			h.logger.Error("hash password", "error", err)
			fail(c, http.StatusInternalServerError, "internal_error", "Could not update the password.")
			return
		}
		value := string(hash)
		passwordHash = &value
	}

	if target.ID == actor.ID && !active {
		fail(c, http.StatusBadRequest, "invalid_request", "You cannot deactivate your own account.")
		return
	}

	wasActiveAdmin := target.Role.Slug == "admin" && target.IsActive
	willBeActiveAdmin := role.Slug == "admin" && active
	if wasActiveAdmin && !willBeActiveAdmin {
		count, err := h.users.CountOtherActiveAdmins(ctx, target.ID)
		if err != nil {
			h.logger.Error("count active admins", "error", err)
			fail(c, http.StatusInternalServerError, "internal_error", "Could not update the user.")
			return
		}
		if count == 0 {
			fail(c, http.StatusConflict, "last_admin", "At least one active administrator is required.")
			return
		}
	}

	updated, err := h.users.Update(ctx, target.ID, store.UpdateUserParams{
		Name:               name,
		Email:              email,
		RoleID:             role.ID,
		IsActive:           active,
		MustChangePassword: mustChangePassword,
		PasswordHash:       passwordHash,
		DirectPermissions:  directPermissions,
	})
	if err != nil {
		if store.IsUniqueViolation(err) {
			fail(c, http.StatusConflict, "email_in_use", "A user with this email already exists.")
			return
		}
		h.logger.Error("update user", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not update the user.")
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": updated})
}

func (h *Handler) DeleteUser(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")
	if !validUUID(id) {
		fail(c, http.StatusNotFound, "not_found", "User not found.")
		return
	}

	target, err := h.users.ByID(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		fail(c, http.StatusNotFound, "not_found", "User not found.")
		return
	}
	if err != nil {
		h.logger.Error("lookup user", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not load the user.")
		return
	}

	actor, _ := currentUser(c)
	if actor.ID == target.ID {
		fail(c, http.StatusBadRequest, "invalid_request", "You cannot delete your own account.")
		return
	}
	if !canManageUser(actor, target) {
		fail(c, http.StatusForbidden, "forbidden", "You cannot manage this user because they have permissions you do not have.")
		return
	}

	if target.Role.Slug == "admin" && target.IsActive {
		count, err := h.users.CountOtherActiveAdmins(ctx, target.ID)
		if err != nil {
			h.logger.Error("count active admins", "error", err)
			fail(c, http.StatusInternalServerError, "internal_error", "Could not delete the user.")
			return
		}
		if count == 0 {
			fail(c, http.StatusConflict, "last_admin", "At least one active administrator is required.")
			return
		}
	}

	if err := h.users.Delete(ctx, target.ID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			fail(c, http.StatusNotFound, "not_found", "User not found.")
			return
		}
		h.logger.Error("delete user", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not delete the user.")
		return
	}

	c.Status(http.StatusNoContent)
}

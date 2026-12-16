package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"animit/backend/internal/store"
)

type roleRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

func (h *Handler) ListRoles(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	roles, err := h.roles.List(c.Request.Context())
	if err != nil {
		h.logger.Error("list roles", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not load roles.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"roles": roles})
}

func (h *Handler) ListPermissions(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	permissions, err := h.permissions.List(c.Request.Context())
	if err != nil {
		h.logger.Error("list permissions", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not load permissions.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"permissions": permissions})
}

// validateRoleRequest normalises input and validates permission codes against
// the permission catalog. It returns normalized permissions and a user-facing
// error message (empty when valid).
func (h *Handler) validateRoleRequest(c *gin.Context, req roleRequest) (string, string, []string, string) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return "", "", nil, "Role name is required."
	}
	if len([]rune(name)) > 80 {
		return "", "", nil, "Role name must be 80 characters or fewer."
	}

	description := strings.TrimSpace(req.Description)
	if len([]rune(description)) > 500 {
		return "", "", nil, "Description must be 500 characters or fewer."
	}

	catalog, err := h.permissions.List(c.Request.Context())
	if err != nil {
		h.logger.Error("load permission catalog", "error", err)
		return "", "", nil, "internal_error"
	}
	valid := make(map[string]struct{}, len(catalog))
	for _, permission := range catalog {
		valid[permission.Code] = struct{}{}
	}

	seen := make(map[string]struct{}, len(req.Permissions))
	permissions := make([]string, 0, len(req.Permissions))
	for _, code := range req.Permissions {
		code = strings.TrimSpace(code)
		if code == "" {
			continue
		}
		if _, ok := valid[code]; !ok {
			return "", "", nil, fmt.Sprintf("Unknown permission: %s.", code)
		}
		if _, dup := seen[code]; dup {
			continue
		}
		seen[code] = struct{}{}
		permissions = append(permissions, code)
	}

	return name, description, permissions, ""
}

func (h *Handler) CreateRole(c *gin.Context) {
	var req roleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "Enter valid role details.")
		return
	}

	name, description, permissions, msg := h.validateRoleRequest(c, req)
	if msg == "internal_error" {
		fail(c, http.StatusInternalServerError, "internal_error", "Could not create the role.")
		return
	}
	if msg != "" {
		fail(c, http.StatusBadRequest, "invalid_request", msg)
		return
	}

	slug := store.Slugify(name)
	if slug == "" {
		fail(c, http.StatusBadRequest, "invalid_request", "Role name must contain letters or numbers.")
		return
	}

	role, err := h.roles.Create(c.Request.Context(), name, slug, description, permissions)
	if err != nil {
		if store.IsUniqueViolation(err) {
			fail(c, http.StatusConflict, "role_exists", "A role with this name already exists.")
			return
		}
		h.logger.Error("create role", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not create the role.")
		return
	}

	c.JSON(http.StatusCreated, gin.H{"role": role})
}

func (h *Handler) UpdateRole(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")
	if !validUUID(id) {
		fail(c, http.StatusNotFound, "not_found", "Role not found.")
		return
	}

	existing, err := h.roles.ByID(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		fail(c, http.StatusNotFound, "not_found", "Role not found.")
		return
	}
	if err != nil {
		h.logger.Error("lookup role", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not load the role.")
		return
	}
	if existing.IsSystem {
		fail(c, http.StatusConflict, "system_role", "System roles cannot be edited.")
		return
	}

	var req roleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "Enter valid role details.")
		return
	}

	name, description, permissions, msg := h.validateRoleRequest(c, req)
	if msg == "internal_error" {
		fail(c, http.StatusInternalServerError, "internal_error", "Could not update the role.")
		return
	}
	if msg != "" {
		fail(c, http.StatusBadRequest, "invalid_request", msg)
		return
	}

	role, err := h.roles.Update(ctx, id, name, description, permissions)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			fail(c, http.StatusNotFound, "not_found", "Role not found.")
			return
		}
		h.logger.Error("update role", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not update the role.")
		return
	}

	c.JSON(http.StatusOK, gin.H{"role": role})
}

func (h *Handler) DeleteRole(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")
	if !validUUID(id) {
		fail(c, http.StatusNotFound, "not_found", "Role not found.")
		return
	}

	role, err := h.roles.ByID(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		fail(c, http.StatusNotFound, "not_found", "Role not found.")
		return
	}
	if err != nil {
		h.logger.Error("lookup role", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not load the role.")
		return
	}
	if role.IsSystem {
		fail(c, http.StatusConflict, "system_role", "System roles cannot be deleted.")
		return
	}
	if role.UserCount > 0 {
		fail(c, http.StatusConflict, "role_in_use", fmt.Sprintf(
			"This role is assigned to %d user(s). Reassign them before deleting.", role.UserCount,
		))
		return
	}

	if err := h.roles.Delete(ctx, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			fail(c, http.StatusNotFound, "not_found", "Role not found.")
			return
		}
		if errors.Is(err, store.ErrRoleInUse) {
			fail(c, http.StatusConflict, "role_in_use", "This role is assigned to users. Reassign them before deleting.")
			return
		}
		h.logger.Error("delete role", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Could not delete the role.")
		return
	}

	c.Status(http.StatusNoContent)
}

package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"animit/backend/internal/auth"
	"animit/backend/internal/config"
	"animit/backend/internal/store"
)

// A valid bcrypt hash used to keep response times similar when the email does
// not exist. It never matches a real password.
const dummyPasswordHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

const rememberTTL = 30 * 24 * time.Hour

type Handler struct {
	cfg          config.Config
	users        *store.Users
	tokens       *auth.Tokens
	pool         *pgxpool.Pool
	logger       *slog.Logger
	loginLimiter *loginLimiter
}

func NewHandler(cfg config.Config, users *store.Users, tokens *auth.Tokens, pool *pgxpool.Pool, logger *slog.Logger) *Handler {
	return &Handler{
		cfg:          cfg,
		users:        users,
		tokens:       tokens,
		pool:         pool,
		logger:       logger,
		loginLimiter: newLoginLimiter(10, time.Minute),
	}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

type userResponse struct {
	User store.User `json:"user"`
}

func (h *Handler) Login(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "Enter your email and password.")
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !validEmail(email) || req.Password == "" {
		fail(c, http.StatusBadRequest, "invalid_request", "Enter a valid email and password.")
		return
	}

	user, err := h.users.ByEmail(c.Request.Context(), email)
	if errors.Is(err, store.ErrNotFound) {
		// Burn the same amount of CPU as a real comparison.
		_ = bcrypt.CompareHashAndPassword([]byte(dummyPasswordHash), []byte(req.Password))
		fail(c, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password.")
		return
	}
	if err != nil {
		h.logger.Error("lookup user", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Something went wrong. Please try again.")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		fail(c, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password.")
		return
	}

	ttl := h.cfg.TokenTTL
	if req.Remember && rememberTTL > ttl {
		ttl = rememberTTL
	}

	token, expiresAt, err := h.tokens.Issue(user.ID, user.Email, user.Name, ttl)
	if err != nil {
		h.logger.Error("issue token", "error", err)
		fail(c, http.StatusInternalServerError, "internal_error", "Something went wrong. Please try again.")
		return
	}

	h.setSessionCookie(c, token, expiresAt, req.Remember)
	c.JSON(http.StatusOK, userResponse{User: user})
}

func (h *Handler) Logout(c *gin.Context) {
	h.clearSessionCookie(c)
	c.Status(http.StatusNoContent)
}

func (h *Handler) Me(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthorized", "You are not signed in.")
		return
	}
	c.JSON(http.StatusOK, userResponse{User: user})
}

func (h *Handler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := h.pool.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "degraded", "database": "down"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "database": "up"})
}

// RequireAuth validates the session cookie (or a Bearer token) and loads the
// user on every request, so deleted accounts lose access immediately.
func (h *Handler) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := ""
		if cookie, err := c.Cookie(h.cfg.CookieName); err == nil {
			raw = cookie
		} else if header := c.GetHeader("Authorization"); strings.HasPrefix(header, "Bearer ") {
			raw = strings.TrimPrefix(header, "Bearer ")
		}

		if raw == "" {
			fail(c, http.StatusUnauthorized, "unauthorized", "You are not signed in.")
			return
		}

		claims, err := h.tokens.Parse(raw)
		if err != nil {
			h.clearSessionCookie(c)
			fail(c, http.StatusUnauthorized, "session_expired", "Your session has expired. Please sign in again.")
			return
		}

		user, err := h.users.ByID(c.Request.Context(), claims.Subject)
		if err != nil {
			h.clearSessionCookie(c)
			if !errors.Is(err, store.ErrNotFound) {
				h.logger.Error("load session user", "error", err)
			}
			fail(c, http.StatusUnauthorized, "unauthorized", "You are not signed in.")
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

func (h *Handler) setSessionCookie(c *gin.Context, token string, expiresAt time.Time, remember bool) {
	maxAge := 0 // session cookie
	if remember {
		maxAge = int(time.Until(expiresAt).Seconds())
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(h.cfg.CookieName, token, maxAge, "/", "", h.cfg.CookieSecure, true)
}

func (h *Handler) clearSessionCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(h.cfg.CookieName, "", -1, "/", "", h.cfg.CookieSecure, true)
}

func currentUser(c *gin.Context) (store.User, bool) {
	value, ok := c.Get("user")
	if !ok {
		return store.User{}, false
	}
	user, ok := value.(store.User)
	return user, ok
}

func validEmail(email string) bool {
	if len(email) < 3 || len(email) > 254 || strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	at := strings.LastIndex(email, "@")
	return at > 0 && at < len(email)-1 && strings.Contains(email[at+1:], ".")
}

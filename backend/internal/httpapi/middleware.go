package httpapi

import (
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// requestLogger emits one structured log line per request.
func requestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		level := slog.LevelInfo
		if c.Writer.Status() >= http.StatusInternalServerError {
			level = slog.LevelError
		} else if c.Writer.Status() >= http.StatusBadRequest {
			level = slog.LevelWarn
		}

		logger.Log(c.Request.Context(), level, "http request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration", time.Since(start).Round(time.Microsecond),
			"ip", c.ClientIP(),
		)
	}
}

// cors allows the configured frontend origins to call the API directly with
// credentials. When the Next.js rewrite proxy is used, requests are same-origin
// and this middleware is a no-op.
func cors(allowedOrigins []string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowed[origin] = struct{}{}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			c.Header("Vary", "Origin")
			if _, ok := allowed[origin]; ok {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Access-Control-Allow-Credentials", "true")
				c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
				c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
				c.Header("Access-Control-Max-Age", "600")
			}
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// limitBody caps request bodies to keep large payloads out of memory.
func limitBody(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}

type window struct {
	count   int
	resetAt time.Time
}

// loginLimiter is a small in-memory fixed-window limiter for login attempts.
// For a multi-replica deployment, back this with Redis instead.
type loginLimiter struct {
	mu       sync.Mutex
	windows  map[string]window
	limit    int
	interval time.Duration
}

func newLoginLimiter(limit int, interval time.Duration) *loginLimiter {
	limiter := &loginLimiter{
		windows:  make(map[string]window),
		limit:    limit,
		interval: interval,
	}
	go limiter.cleanup()
	return limiter
}

func (l *loginLimiter) allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	current, ok := l.windows[key]
	if !ok || now.After(current.resetAt) {
		l.windows[key] = window{count: 1, resetAt: now.Add(l.interval)}
		return true, 0
	}
	if current.count >= l.limit {
		return false, time.Until(current.resetAt)
	}
	current.count++
	l.windows[key] = current
	return true, 0
}

func (l *loginLimiter) cleanup() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		l.mu.Lock()
		for key, w := range l.windows {
			if now.After(w.resetAt) {
				delete(l.windows, key)
			}
		}
		l.mu.Unlock()
	}
}

// rateLimit applies a per-IP fixed-window limiter to a route.
func rateLimit(limiter *loginLimiter, message string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if ok, retryAfter := limiter.allow(c.ClientIP()); !ok {
			seconds := int(retryAfter.Seconds())
			if seconds < 1 {
				seconds = 1
			}
			c.Header("Retry-After", strconv.Itoa(seconds))
			fail(c, http.StatusTooManyRequests, "rate_limited", message)
			return
		}
		c.Next()
	}
}

// rateLimitLogin protects the login endpoint from brute force attempts.
func (h *Handler) rateLimitLogin() gin.HandlerFunc {
	return rateLimit(h.loginLimiter, "Too many login attempts. Please try again shortly.")
}

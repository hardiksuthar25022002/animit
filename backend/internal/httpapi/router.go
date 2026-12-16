package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"animit/backend/internal/auth"
	"animit/backend/internal/config"
	"animit/backend/internal/store"
)

func NewRouter(cfg config.Config, users *store.Users, tokens *auth.Tokens, pool *pgxpool.Pool, logger *slog.Logger) *gin.Engine {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	handler := NewHandler(cfg, users, tokens, pool, logger)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(requestLogger(logger))
	router.Use(cors(cfg.AllowedOrigins))
	router.Use(limitBody(1 << 20)) // 1 MiB
	_ = router.SetTrustedProxies(nil)

	api := router.Group("/api")
	{
		api.GET("/health", handler.Health)

		authGroup := api.Group("/auth")
		{
			authGroup.POST("/login", handler.rateLimitLogin(), handler.Login)
			authGroup.POST("/logout", handler.Logout)
			authGroup.GET("/me", handler.RequireAuth(), handler.Me)
		}
	}

	router.NoRoute(func(c *gin.Context) {
		fail(c, http.StatusNotFound, "not_found", "The requested resource was not found.")
	})

	return router
}

// Server builds an http.Server with sensible timeouts.
func Server(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

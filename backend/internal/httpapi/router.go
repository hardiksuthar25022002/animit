package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"animit/backend/internal/auth"
	"animit/backend/internal/config"
	"animit/backend/internal/mail"
	"animit/backend/internal/store"
)

func NewRouter(
	cfg config.Config,
	users *store.Users,
	roles *store.Roles,
	permissions *store.Permissions,
	tokens *auth.Tokens,
	resetOTPs *store.PasswordReset,
	mailer *mail.Mailer,
	db *gorm.DB,
	logger *slog.Logger,
) *gin.Engine {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	handler := NewHandler(cfg, users, roles, permissions, tokens, resetOTPs, mailer, db, logger)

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
			authGroup.POST("/forgot-password",
				rateLimit(handler.forgotLimiter, "Too many password reset requests. Please try again shortly."),
				handler.ForgotPassword,
			)
			authGroup.POST("/reset-password",
				rateLimit(handler.resetLimiter, "Too many password reset attempts. Please try again shortly."),
				handler.ResetPassword,
			)
			authGroup.POST("/change-password",
				handler.RequireAuth(),
				handler.ChangePassword,
			)
		}

		protected := api.Group("")
		protected.Use(handler.RequireAuth(), handler.RequirePasswordChanged())
		{
			protected.GET("/permissions",
				handler.RequireAnyPermission(
					"roles.view", "roles.create", "roles.update",
					"users.view", "users.create", "users.update",
				),
				handler.ListPermissions,
			)

			userRoutes := protected.Group("/users")
			{
				userRoutes.GET("", handler.RequirePermission("users.view"), handler.ListUsers)
				userRoutes.POST("", handler.RequirePermission("users.create"), handler.CreateUser)
				userRoutes.PATCH("/:id", handler.RequirePermission("users.update"), handler.UpdateUser)
				userRoutes.DELETE("/:id", handler.RequirePermission("users.delete"), handler.DeleteUser)
			}

			roleRoutes := protected.Group("/roles")
			{
				// Any user-management or role permission may read role choices so
				// managers can assign roles without role-management access.
				roleRoutes.GET("", handler.RequireAnyPermission(
					"roles.view", "users.view", "users.create", "users.update",
				), handler.ListRoles)
				roleRoutes.POST("", handler.RequirePermission("roles.create"), handler.CreateRole)
				roleRoutes.PATCH("/:id", handler.RequirePermission("roles.update"), handler.UpdateRole)
				roleRoutes.DELETE("/:id", handler.RequirePermission("roles.delete"), handler.DeleteRole)
			}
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

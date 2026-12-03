package routes

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/internal/handler/health"
	"github.com/azrilpramudia/hidropedia-platform/internal/middleware"
	"github.com/azrilpramudia/hidropedia-platform/internal/modules/auth"
	"github.com/gin-gonic/gin"
)

func New(logger *slog.Logger, allowedOrigins []string, healthHandler *health.Handler, authHandler *auth.HTTPHandler, sessionService middleware.SessionAuthenticator, secureCookies bool) (*gin.Engine, error) {
	router := gin.New()
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("configure trusted proxies: %w", err)
	}
	router.Use(
		middleware.RequestID(logger),
		middleware.CORS(allowedOrigins),
		middleware.AccessLog(logger),
		middleware.Recovery(logger),
	)
	router.GET("/health/live", healthHandler.Live)
	router.GET("/health/ready", healthHandler.Ready)

	sessionCookieName, csrfCookieName := auth.CookieNames(secureCookies)
	authRoutes := router.Group("/api/v1/auth")
	authRoutes.POST("/login", middleware.RequireTrustedOrigin(allowedOrigins), middleware.NewLoginRateLimiter(10, 15*time.Minute).Middleware(), authHandler.Login)
	sessionRoutes := authRoutes.Group("")
	sessionRoutes.Use(middleware.RequireAuthentication(sessionService, sessionCookieName, logger))
	sessionRoutes.GET("/me", authHandler.Me)
	sessionRoutes.POST("/refresh", middleware.RequireCSRF(csrfCookieName), authHandler.Refresh)
	sessionRoutes.POST("/logout", middleware.RequireCSRF(csrfCookieName), authHandler.Logout)
	return router, nil
}

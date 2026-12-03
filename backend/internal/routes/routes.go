package routes

import (
	"fmt"
	"log/slog"

	"github.com/azrilpramudia/hidropedia-platform/internal/handler/health"
	"github.com/azrilpramudia/hidropedia-platform/internal/middleware"
	"github.com/gin-gonic/gin"
)

func New(logger *slog.Logger, allowedOrigins []string, healthHandler *health.Handler) (*gin.Engine, error) {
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
	return router, nil
}

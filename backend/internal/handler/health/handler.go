package health

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/pkg/response"
	"github.com/gin-gonic/gin"
)

type DatabaseChecker interface {
	Ping(context.Context) error
}

type DependencyChecker interface{ Check(context.Context) error }

type Handler struct {
	database     DatabaseChecker
	checkTimeout time.Duration
	logger       *slog.Logger
	dependencies []DependencyChecker
}

func NewHandler(database DatabaseChecker, checkTimeout time.Duration, logger *slog.Logger, dependencies ...DependencyChecker) *Handler {
	return &Handler{database: database, checkTimeout: checkTimeout, logger: logger, dependencies: dependencies}
}

func (h *Handler) Live(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.checkTimeout)
	defer cancel()
	if err := h.database.Ping(ctx); err != nil {
		h.logger.ErrorContext(ctx, "database readiness check failed", "error", err)
		response.WriteError(c, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "Service is not ready.", nil)
		return
	}
	for _, dependency := range h.dependencies {
		if err := dependency.Check(ctx); err != nil {
			h.logger.ErrorContext(ctx, "dependency readiness check failed", "error", err)
			response.WriteError(c, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "Service is not ready.", nil)
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}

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

type Handler struct {
	database     DatabaseChecker
	checkTimeout time.Duration
	logger       *slog.Logger
}

func NewHandler(database DatabaseChecker, checkTimeout time.Duration, logger *slog.Logger) *Handler {
	return &Handler{database: database, checkTimeout: checkTimeout, logger: logger}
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
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}

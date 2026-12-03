package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func AccessLog(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()

		status := c.Writer.Status()
		attributes := []any{
			"request_id", c.GetString("request_id"),
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", status,
			"duration_ms", time.Since(started).Milliseconds(),
		}
		if status >= 500 {
			logger.ErrorContext(c.Request.Context(), "HTTP request", attributes...)
			return
		}
		logger.InfoContext(c.Request.Context(), "HTTP request", attributes...)
	}
}

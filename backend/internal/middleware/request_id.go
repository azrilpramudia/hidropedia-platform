package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"

	"github.com/azrilpramudia/hidropedia-platform/pkg/response"
	"github.com/gin-gonic/gin"
)

const requestIDHeader = "X-Request-ID"

func RequestID(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		var id [16]byte
		if _, err := rand.Read(id[:]); err != nil {
			logger.ErrorContext(c.Request.Context(), "generate request id", "error", err)
			response.WriteInternalError(c)
			return
		}
		requestID := hex.EncodeToString(id[:])
		c.Set("request_id", requestID)
		c.Writer.Header().Set(requestIDHeader, requestID)
		c.Next()
	}
}

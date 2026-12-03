package middleware

import (
	"log/slog"
	"reflect"

	"github.com/azrilpramudia/hidropedia-platform/pkg/response"
	"github.com/gin-gonic/gin"
)

func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.ErrorContext(c.Request.Context(), "recovered HTTP handler panic",
					"request_id", c.GetString("request_id"),
					"panic_type", reflect.TypeOf(recovered).String(),
				)
				if !c.Writer.Written() {
					response.WriteInternalError(c)
				}
				c.Abort()
			}
		}()
		c.Next()
	}
}

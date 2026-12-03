package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ErrorEnvelope struct {
	Code      string       `json:"code"`
	Message   string       `json:"message"`
	Details   []FieldError `json:"details"`
	RequestID string       `json:"request_id"`
}

type SuccessEnvelope struct {
	Data any `json:"data"`
	Meta any `json:"meta"`
}

func WriteSuccess(c *gin.Context, status int, data any) {
	c.JSON(status, SuccessEnvelope{Data: data, Meta: nil})
}

func WriteError(c *gin.Context, status int, code, message string, details []FieldError) {
	if details == nil {
		details = []FieldError{}
	}
	c.AbortWithStatusJSON(status, gin.H{
		"error": ErrorEnvelope{
			Code:      code,
			Message:   message,
			Details:   details,
			RequestID: c.GetString("request_id"),
		},
	})
}

func WriteInternalError(c *gin.Context) {
	WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred.", nil)
}

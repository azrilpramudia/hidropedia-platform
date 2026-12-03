package middleware

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"

	"github.com/azrilpramudia/hidropedia-platform/internal/modules/auth"
	"github.com/azrilpramudia/hidropedia-platform/pkg/response"
	"github.com/gin-gonic/gin"
)

type SessionAuthenticator interface {
	AuthenticateSession(context.Context, string) (auth.Principal, error)
}

func RequireAuthentication(service SessionAuthenticator, cookieName string, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(cookieName)
		if err != nil {
			response.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Authentication is required.", nil)
			return
		}
		principal, err := service.AuthenticateSession(c.Request.Context(), token)
		if err != nil {
			if !errors.Is(err, auth.ErrInvalidSession) {
				logger.ErrorContext(c.Request.Context(), "authenticate admin session failed", "request_id", c.GetString("request_id"), "error", err)
				response.WriteInternalError(c)
				return
			}
			response.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Authentication is required.", nil)
			return
		}
		c.Set(auth.PrincipalContextKey, principal)
		c.Next()
	}
}

func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		principal, ok := auth.PrincipalFromContext(c)
		if !ok {
			response.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Authentication is required.", nil)
			return
		}
		for _, current := range principal.Roles {
			if current == role {
				c.Next()
				return
			}
		}
		response.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Permission denied.", nil)
	}
}

func RequireCSRF(csrfCookieName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		principal, ok := auth.PrincipalFromContext(c)
		cookieToken, cookieErr := c.Cookie(csrfCookieName)
		headerToken := c.GetHeader("X-CSRF-Token")
		if !ok || cookieErr != nil || headerToken == "" || len(headerToken) != len(cookieToken) || subtle.ConstantTimeCompare([]byte(headerToken), []byte(cookieToken)) != 1 {
			response.WriteError(c, http.StatusForbidden, "CSRF_VALIDATION_FAILED", "CSRF validation failed.", nil)
			return
		}
		hash := sha256.Sum256([]byte(cookieToken))
		if len(principal.CSRFTokenHash) != len(hash) || subtle.ConstantTimeCompare(hash[:], principal.CSRFTokenHash) != 1 {
			response.WriteError(c, http.StatusForbidden, "CSRF_VALIDATION_FAILED", "CSRF validation failed.", nil)
			return
		}
		c.Next()
	}
}

func RequireTrustedOrigin(allowedOrigins []string) gin.HandlerFunc {
	allowlist := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowlist[origin] = struct{}{}
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if _, allowed := allowlist[origin]; !allowed {
			response.WriteError(c, http.StatusForbidden, "ORIGIN_DENIED", "Request origin is not allowed.", nil)
			return
		}
		c.Next()
	}
}

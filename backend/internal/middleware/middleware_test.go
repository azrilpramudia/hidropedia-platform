package middleware

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/internal/modules/auth"
	"github.com/gin-gonic/gin"
)

type fakeAuthenticator struct{ principal auth.Principal }

func (f fakeAuthenticator) AuthenticateSession(context.Context, string) (auth.Principal, error) {
	return f.principal, nil
}

func testLogger(output *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, nil))
}

func TestRequestIDIsReturnedAndIncludedInError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var logs bytes.Buffer
	router := gin.New()
	router.Use(RequestID(testLogger(&logs)))
	router.GET("/failure", func(c *gin.Context) {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"request_id": c.GetString("request_id")}})
	})

	request := httptest.NewRequest(http.MethodGet, "/failure", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	requestID := response.Header().Get(requestIDHeader)
	if response.Code != http.StatusBadRequest || len(requestID) != 32 {
		t.Fatalf("status=%d request_id=%q", response.Code, requestID)
	}
	var body struct {
		Error struct {
			RequestID string `json:"request_id"`
		} `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Error.RequestID != requestID {
		t.Fatalf("body request_id=%q, header request_id=%q", body.Error.RequestID, requestID)
	}
}

func TestCORSAllowsOriginAndRejectsDisallowedPreflight(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RequestID(slog.New(slog.DiscardHandler)), CORS([]string{"https://hidropedia.example"}))
	router.GET("/resource", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	router.OPTIONS("/resource", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	allowed := httptest.NewRequest(http.MethodGet, "/resource", nil)
	allowed.Header.Set("Origin", "https://hidropedia.example")
	allowedResponse := httptest.NewRecorder()
	router.ServeHTTP(allowedResponse, allowed)
	if allowedResponse.Header().Get("Access-Control-Allow-Origin") != "https://hidropedia.example" {
		t.Fatalf("allowed origin header missing: %v", allowedResponse.Header())
	}
	if allowedResponse.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("credentialed CORS header missing: %v", allowedResponse.Header())
	}

	disallowed := httptest.NewRequest(http.MethodOptions, "/resource", nil)
	disallowed.Header.Set("Origin", "https://untrusted.example")
	disallowedResponse := httptest.NewRecorder()
	router.ServeHTTP(disallowedResponse, disallowed)
	if disallowedResponse.Code != http.StatusForbidden || !strings.Contains(disallowedResponse.Body.String(), "CORS_ORIGIN_DENIED") {
		t.Fatalf("unexpected disallowed preflight response: %d %s", disallowedResponse.Code, disallowedResponse.Body.String())
	}
}

func TestRecoveryReturnsSanitizedError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var logs bytes.Buffer
	logger := testLogger(&logs)
	router := gin.New()
	router.Use(RequestID(logger), AccessLog(logger), Recovery(logger))
	router.GET("/panic", func(c *gin.Context) { panic("sensitive internal detail") })

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d, want 500", response.Code)
	}
	if strings.Contains(response.Body.String(), "sensitive internal detail") {
		t.Fatalf("response leaked panic value: %s", response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "INTERNAL_ERROR") || !strings.Contains(response.Body.String(), "request_id") {
		t.Fatalf("response missing standard error fields: %s", response.Body.String())
	}
	if !strings.Contains(logs.String(), "recovered HTTP handler panic") {
		t.Fatalf("structured recovery log missing: %s", logs.String())
	}
}

func TestAuthenticationRoleAndCSRFGuards(t *testing.T) {
	gin.SetMode(gin.TestMode)
	csrfToken := "csrf-test-token"
	csrfHash := sha256.Sum256([]byte(csrfToken))
	principal := auth.Principal{ID: "editor-id", Roles: []string{"editor"}, CSRFTokenHash: csrfHash[:]}
	router := gin.New()
	router.Use(RequireAuthentication(fakeAuthenticator{principal: principal}, "session", slog.New(slog.DiscardHandler)))
	router.POST("/admin", RequireCSRF("csrf"), RequireRole("admin"), func(c *gin.Context) { c.Status(http.StatusNoContent) })

	missingToken := httptest.NewRequest(http.MethodPost, "/admin", nil)
	missingToken.AddCookie(&http.Cookie{Name: "session", Value: "opaque"})
	missingResponse := httptest.NewRecorder()
	router.ServeHTTP(missingResponse, missingToken)
	if missingResponse.Code != http.StatusForbidden {
		t.Fatalf("missing CSRF status=%d, want 403", missingResponse.Code)
	}

	csrfRequest := httptest.NewRequest(http.MethodPost, "/admin", nil)
	csrfRequest.AddCookie(&http.Cookie{Name: "session", Value: "opaque"})
	csrfRequest.AddCookie(&http.Cookie{Name: "csrf", Value: csrfToken})
	csrfRequest.Header.Set("X-CSRF-Token", csrfToken)
	csrfResponse := httptest.NewRecorder()
	router.ServeHTTP(csrfResponse, csrfRequest)
	if csrfResponse.Code != http.StatusForbidden {
		t.Fatalf("editor role status=%d, want 403", csrfResponse.Code)
	}

	principal.Roles = []string{"admin"}
	adminRouter := gin.New()
	adminRouter.Use(RequireAuthentication(fakeAuthenticator{principal: principal}, "session", slog.New(slog.DiscardHandler)))
	adminRouter.POST("/admin", RequireCSRF("csrf"), RequireRole("admin"), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	adminRequest := httptest.NewRequest(http.MethodPost, "/admin", nil)
	adminRequest.AddCookie(&http.Cookie{Name: "session", Value: "opaque"})
	adminRequest.AddCookie(&http.Cookie{Name: "csrf", Value: csrfToken})
	adminRequest.Header.Set("X-CSRF-Token", csrfToken)
	adminResponse := httptest.NewRecorder()
	adminRouter.ServeHTTP(adminResponse, adminRequest)
	if adminResponse.Code != http.StatusNoContent {
		t.Fatalf("admin request status=%d, want 204", adminResponse.Code)
	}
}

func TestLoginRateLimitAndTrustedOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	limiter := NewLoginRateLimiter(2, time.Hour)
	router.POST("/login", RequireTrustedOrigin([]string{"https://hidropedia.example"}), limiter.Middleware(), func(c *gin.Context) {
		c.Status(http.StatusUnauthorized)
	})

	for attempt := 1; attempt <= 3; attempt++ {
		request := httptest.NewRequest(http.MethodPost, "/login", nil)
		request.Header.Set("Origin", "https://hidropedia.example")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		wantStatus := http.StatusUnauthorized
		if attempt == 3 {
			wantStatus = http.StatusTooManyRequests
		}
		if response.Code != wantStatus {
			t.Fatalf("attempt %d status=%d, want %d", attempt, response.Code, wantStatus)
		}
	}

	missingOrigin := httptest.NewRequest(http.MethodPost, "/login", nil)
	missingOriginResponse := httptest.NewRecorder()
	router.ServeHTTP(missingOriginResponse, missingOrigin)
	if missingOriginResponse.Code != http.StatusForbidden {
		t.Fatalf("missing origin status=%d, want 403", missingOriginResponse.Code)
	}
}

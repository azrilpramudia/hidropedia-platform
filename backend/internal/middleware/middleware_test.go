package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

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

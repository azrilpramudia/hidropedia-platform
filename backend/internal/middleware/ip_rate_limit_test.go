package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestIPRateLimiterCountsRequestsByClient(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := NewIPRateLimiter(2, time.Minute)
	router := gin.New()
	router.POST("/public", limiter.Middleware(), func(c *gin.Context) { c.Status(http.StatusCreated) })
	for attempt := 1; attempt <= 3; attempt++ {
		req := httptest.NewRequest(http.MethodPost, "/public", nil)
		req.RemoteAddr = "192.0.2.10:1234"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		expected := http.StatusCreated
		if attempt == 3 {
			expected = http.StatusTooManyRequests
		}
		if rec.Code != expected {
			t.Fatalf("attempt %d status=%d want=%d", attempt, rec.Code, expected)
		}
	}
}

package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/pkg/response"
	"github.com/gin-gonic/gin"
)

type ipWindow struct {
	started time.Time
	count   int
}
type IPRateLimiter struct {
	mu       sync.Mutex
	clients  map[string]ipWindow
	limit    int
	window   time.Duration
	maxSlots int
	now      func() time.Time
}

func NewIPRateLimiter(limit int, window time.Duration) *IPRateLimiter {
	return &IPRateLimiter{clients: make(map[string]ipWindow), limit: limit, window: window, maxSlots: 10000, now: time.Now}
}

func (l *IPRateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		client := c.ClientIP()
		now := l.now()
		l.mu.Lock()
		entry, exists := l.clients[client]
		if exists && now.Sub(entry.started) >= l.window {
			delete(l.clients, client)
			exists = false
		}
		if !exists && len(l.clients) >= l.maxSlots {
			for ip, window := range l.clients {
				if now.Sub(window.started) >= l.window {
					delete(l.clients, ip)
				}
			}
			if len(l.clients) >= l.maxSlots {
				l.mu.Unlock()
				rateLimited(c, l.window)
				return
			}
		}
		if exists && entry.count >= l.limit {
			l.mu.Unlock()
			rateLimited(c, l.window-now.Sub(entry.started))
			return
		}
		if !exists {
			entry = ipWindow{started: now}
		}
		entry.count++
		l.clients[client] = entry
		l.mu.Unlock()
		c.Next()
	}
}

func rateLimited(c *gin.Context, retry time.Duration) {
	seconds := int(retry.Seconds())
	if seconds < 1 {
		seconds = 1
	}
	c.Header("Retry-After", strconv.Itoa(seconds))
	response.WriteError(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests. Try again later.", nil)
}

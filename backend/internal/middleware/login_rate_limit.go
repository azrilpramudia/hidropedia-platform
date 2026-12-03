package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/pkg/response"
	"github.com/gin-gonic/gin"
)

type loginWindow struct {
	started time.Time
	count   int
}

type LoginRateLimiter struct {
	mu       sync.Mutex
	clients  map[string]loginWindow
	limit    int
	window   time.Duration
	maxSlots int
	now      func() time.Time
}

func NewLoginRateLimiter(limit int, window time.Duration) *LoginRateLimiter {
	return &LoginRateLimiter{clients: make(map[string]loginWindow), limit: limit, window: window, maxSlots: 10000, now: time.Now}
}

func (l *LoginRateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		client := c.ClientIP()
		now := l.now()
		l.mu.Lock()
		entry, exists := l.clients[client]
		if exists && now.Sub(entry.started) >= l.window {
			delete(l.clients, client)
			exists = false
		}
		if exists && entry.count >= l.limit {
			l.mu.Unlock()
			c.Header("Retry-After", strconv.Itoa(int(l.window.Seconds())))
			response.WriteError(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many login attempts. Try again later.", nil)
			return
		}
		if !exists && len(l.clients) >= l.maxSlots {
			l.pruneExpired(now)
			if len(l.clients) >= l.maxSlots {
				l.mu.Unlock()
				response.WriteError(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many login attempts. Try again later.", nil)
				return
			}
		}
		l.mu.Unlock()

		c.Next()
		status := c.Writer.Status()
		l.mu.Lock()
		defer l.mu.Unlock()
		if status == http.StatusOK {
			delete(l.clients, client)
			return
		}
		if status != http.StatusUnauthorized {
			return
		}
		entry, exists = l.clients[client]
		if !exists || now.Sub(entry.started) >= l.window {
			entry = loginWindow{started: now}
		}
		entry.count++
		l.clients[client] = entry
	}
}

func (l *LoginRateLimiter) pruneExpired(now time.Time) {
	for client, entry := range l.clients {
		if now.Sub(entry.started) >= l.window {
			delete(l.clients, client)
		}
	}
}

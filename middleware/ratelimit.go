package middleware

import (
	"sync"
	"time"

	"payment-api/internal/response"

	"github.com/gin-gonic/gin"
)

type limiter struct {
	count int
	start time.Time
}

type RateLimiter struct {
	mu      sync.Mutex
	clients map[string]*limiter
	limit   int
	window  time.Duration
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	r := &RateLimiter{clients: make(map[string]*limiter), limit: limit, window: window}
	go r.cleanup()
	return r
}

func (r *RateLimiter) cleanup() {
	ticker := time.NewTicker(r.window)
	for range ticker.C {
		r.mu.Lock()
		for k, v := range r.clients {
			if time.Since(v.start) > r.window {
				delete(r.clients, k)
			}
		}
		r.mu.Unlock()
	}
}

func (r *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.ClientIP()
		r.mu.Lock()
		l, ok := r.clients[key]
		if !ok || time.Since(l.start) > r.window {
			l = &limiter{count: 1, start: time.Now()}
			r.clients[key] = l
		} else {
			l.count++
		}
		if l.count > r.limit {
			r.mu.Unlock()
			response.TooManyRequests(c)
			return
		}
		r.mu.Unlock()
		c.Next()
	}
}

func RateLimit(limit int, window time.Duration) gin.HandlerFunc {
	return NewRateLimiter(limit, window).Middleware()
}

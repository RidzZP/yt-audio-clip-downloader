package api

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type IPRateLimiter struct {
	ips         map[string][]time.Time
	mu          sync.Mutex
	maxRequests int
	window      time.Duration
}

// NewIPRateLimiter creates a new rate limiter that allows maxRequests within the duration window
func NewIPRateLimiter(maxRequests int, window time.Duration) *IPRateLimiter {
	limiter := &IPRateLimiter{
		ips:         make(map[string][]time.Time),
		maxRequests: maxRequests,
		window:      window,
	}

	go limiter.cleanupWorker()

	return limiter
}

// Limit returns a Gin middleware for rate limiting
func (l *IPRateLimiter) Limit() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		l.mu.Lock()
		now := time.Now()

		requests := l.ips[ip]
		var activeRequests []time.Time
		for _, t := range requests {
			if now.Sub(t) < l.window {
				activeRequests = append(activeRequests, t)
			}
		}

		if len(activeRequests) >= l.maxRequests {
			l.ips[ip] = activeRequests
			l.mu.Unlock()
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded. Maximum 20 requests per hour.",
			})
			c.Abort()
			return
		}

		activeRequests = append(activeRequests, now)
		l.ips[ip] = activeRequests
		l.mu.Unlock()

		c.Next()
	}
}

func (l *IPRateLimiter) cleanupWorker() {
	ticker := time.NewTicker(10 * time.Minute)
	for range ticker.C {
		l.mu.Lock()
		now := time.Now()
		for ip, requests := range l.ips {
			var activeRequests []time.Time
			for _, t := range requests {
				if now.Sub(t) < l.window {
					activeRequests = append(activeRequests, t)
				}
			}
			if len(activeRequests) == 0 {
				delete(l.ips, ip)
			} else {
				l.ips[ip] = activeRequests
			}
		}
		l.mu.Unlock()
	}
}

// CORSMiddleware returns standard CORS headers
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

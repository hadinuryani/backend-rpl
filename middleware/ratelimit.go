package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type clientRecord struct {
	count     int
	resetTime time.Time
}

// RateLimiter creates a thread-safe, in-memory rate limiting middleware.
// It limits incoming requests per client IP within the specified window.
func RateLimiter(maxRequests int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	clients := make(map[string]*clientRecord)

	// Background routine to evict expired records and prevent unbounded memory growth
	go func() {
		ticker := time.NewTicker(window * 2)
		for range ticker.C {
			mu.Lock()
			now := time.Now()
			for ip, record := range clients {
				if now.After(record.resetTime) {
					delete(clients, ip)
				}
			}
			mu.Unlock()
		}
	}()

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		record, exists := clients[ip]
		if !exists || now.After(record.resetTime) {
			clients[ip] = &clientRecord{
				count:     1,
				resetTime: now.Add(window),
			}
			mu.Unlock()
			c.Next()
			return
		}

		if record.count >= maxRequests {
			retryAfter := int(time.Until(record.resetTime).Seconds())
			if retryAfter < 1 {
				retryAfter = 1
			}
			mu.Unlock()

			c.Header("Retry-After", strconv.Itoa(retryAfter))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "Terlalu banyak permintaan. Silakan coba beberapa saat lagi.",
			})
			c.Abort()
			return
		}

		record.count++
		mu.Unlock()
		c.Next()
	}
}

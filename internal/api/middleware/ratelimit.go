package middleware

import (
	"net/http"
	"sistemaTenis/internal/api"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type ipBucket struct {
	count   int
	resetAt time.Time
}

// NewIPRateLimiter cria um middleware thread-safe de limitação de requisições por IP em janela fixa.
func NewIPRateLimiter(maxRequests int, window time.Duration) gin.HandlerFunc {
	if maxRequests <= 0 {
		maxRequests = 20
	}
	if window <= 0 {
		window = time.Minute
	}

	var (
		mu          sync.Mutex
		buckets     = make(map[string]*ipBucket)
		lastCleanup = time.Now()
	)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		if ip == "" {
			ip = "unknown"
		}

		now := time.Now()
		mu.Lock()
		if now.Sub(lastCleanup) >= window*2 {
			for k, b := range buckets {
				if !now.Before(b.resetAt) {
					delete(buckets, k)
				}
			}
			lastCleanup = now
		}

		b, exists := buckets[ip]
		if !exists || !now.Before(b.resetAt) {
			buckets[ip] = &ipBucket{
				count:   1,
				resetAt: now.Add(window),
			}
			mu.Unlock()
			c.Next()
			return
		}

		if b.count >= maxRequests {
			mu.Unlock()
			api.RespondError(c, http.StatusTooManyRequests, "RATE_LIMITED", "muitas tentativas em curto intervalo; aguarde antes de tentar novamente")
			return
		}

		b.count++
		mu.Unlock()
		c.Next()
	}
}

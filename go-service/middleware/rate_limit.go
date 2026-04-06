package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/campus-connect/go-service/models"
	"github.com/gin-gonic/gin"
)

type rateLimiter struct {
	mu     sync.Mutex
	tokens map[string]float64
	last   map[string]time.Time
	rate   float64
	burst  float64
}

var limiter = &rateLimiter{
	tokens: make(map[string]float64),
	last:   make(map[string]time.Time),
	rate:   60.0, // 60 requests
	burst:  60.0, // per 60 seconds (1 req / sec)
}

func RateLimitingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter.mu.Lock()

		now := time.Now()
		if _, exists := limiter.last[ip]; !exists {
			limiter.tokens[ip] = limiter.burst
			limiter.last[ip] = now
		}

		// Calculate tokens to add
		elapsed := now.Sub(limiter.last[ip]).Seconds()
		limiter.tokens[ip] += elapsed * (limiter.rate / 60.0) // 60 requests per 60 seconds (1 per sec)
		if limiter.tokens[ip] > limiter.burst {
			limiter.tokens[ip] = limiter.burst
		}

		if limiter.tokens[ip] < 1.0 {
			limiter.mu.Unlock()
			c.Header("Retry-After", strconv.Itoa(int(limiter.burst/limiter.rate)*60))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, models.RFC7807Error{
				Type:     "https://campusconnect.local/errors/too-many-requests",
				Title:    "Too Many Requests",
				Status:   http.StatusTooManyRequests,
				Detail:   "Rate limit exceeded",
				Instance: c.Request.URL.Path,
			})
			return
		}

		limiter.tokens[ip]--
		limiter.last[ip] = now
		limiter.mu.Unlock()

		c.Next()
	}
}

func GlobalErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			// Get the last error
			err := c.Errors.Last()
			c.JSON(http.StatusInternalServerError, models.RFC7807Error{
				Type:     "https://campusconnect.local/errors/internal",
				Title:    "Internal Server Error",
				Status:   http.StatusInternalServerError,
				Detail:   err.Error(),
				Instance: c.Request.URL.Path,
			})
		}
	}
}

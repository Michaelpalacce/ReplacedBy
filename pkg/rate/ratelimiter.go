package rate

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hashicorp/golang-lru/v2/expirable"
	"golang.org/x/time/rate"
)

var ipCache = expirable.NewLRU[string, *rate.Limiter](10000, nil, time.Hour)

// RateLimiter is a simple rate limit middleware that can be added to a route.
// This allows for max 1 request from the same IP every 10 seconds
// Storing this in memory instead of in redis simplifies the setup, but also means that each instance will have it's own counter. This is ok.
// Ref: https://carlosmv.hashnode.dev/building-a-simple-rate-limiter-middleware-in-go-using-gin
func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.GetHeader("X-Forwarded-For")
		if ip == "" {
			ip = c.ClientIP()
		}

		limiter, ok := ipCache.Get(ip)
		if !ok {
			limiter = rate.NewLimiter(rate.Every(20*time.Second), 1)
			ipCache.Add(ip, limiter)
		}

		if !limiter.Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Too many requests. Please slow down.",
			})
			return
		}

		c.Next()
	}
}

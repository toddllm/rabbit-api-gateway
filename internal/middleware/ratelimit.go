package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

var limiter = rate.NewLimiter(rate.Limit(100), 200) // Global limiter fallback

// RateLimit implements Redis-based rate limiting
func RateLimit(rdb *redis.Client, requestsPerMinute int) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := context.Background()

		// Use IP address as rate limit key (or player_id if authenticated)
		key := c.ClientIP()
		if playerID, exists := c.Get("player_id"); exists {
			key = fmt.Sprintf("ratelimit:%v", playerID)
		} else {
			key = fmt.Sprintf("ratelimit:%s", key)
		}

		// Redis-based sliding window rate limiter
		now := time.Now().Unix()
		windowStart := now - 60 // 60 second window

		pipe := rdb.Pipeline()

		// Remove old entries
		pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))

		// Count requests in current window
		countCmd := pipe.ZCard(ctx, key)

		// Add current request
		pipe.ZAdd(ctx, key, redis.Z{
			Score:  float64(now),
			Member: fmt.Sprintf("%d", now),
		})

		// Set expiry
		pipe.Expire(ctx, key, 65*time.Second)

		// Execute pipeline
		_, err := pipe.Exec(ctx)
		if err != nil {
			// Fallback to in-memory limiter if Redis fails
			if !limiter.Allow() {
				c.JSON(http.StatusTooManyRequests, gin.H{
					"error": "Rate limit exceeded",
				})
				c.Abort()
				return
			}
			c.Next()
			return
		}

		// Check rate limit
		count := countCmd.Val()
		if count > int64(requestsPerMinute) {
			retryAfter := 60 - (now - windowStart)
			c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", requestsPerMinute))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", now+retryAfter))
			c.Header("Retry-After", fmt.Sprintf("%d", retryAfter))

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":       "Rate limit exceeded",
				"retry_after": retryAfter,
			})
			c.Abort()
			return
		}

		// Add rate limit headers
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", requestsPerMinute))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", requestsPerMinute-int(count)))
		c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", now+60))

		c.Next()
	}
}

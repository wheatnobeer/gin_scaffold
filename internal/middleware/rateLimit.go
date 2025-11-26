package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/juju/ratelimit"
)

// RateLimitMiddleware 一个限流令牌桶，每秒放x个令牌，如果取到令牌就放行，取不到则排队等待
func RateLimitMiddleware(fillInterval time.Duration, cap int64) func(c *gin.Context) {
	bucket := ratelimit.NewBucket(fillInterval, cap)
	return func(c *gin.Context) {
		bucket.Wait(1)
		c.Next()
	}
}

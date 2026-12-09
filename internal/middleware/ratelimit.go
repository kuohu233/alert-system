package middleware

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	goredis "github.com/redis/go-redis/v9"

	"github.com/kuohu233/alert-system/internal/model"
)

func RateLimit(client *goredis.Client, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		key := fmt.Sprintf("ratelimit:%s", c.ClientIP())

		count, err := client.Incr(ctx, key).Result()
		if err != nil {
			// Redis 出故障时放行，不能因为限流组件挂了让整个服务不可用
			log.Printf("ratelimit redis error: %v", err)
			c.Next()
			return
		}

		if count == 1 {
			client.Expire(ctx, key, window)
		}

		if count > int64(limit) {
			c.Header("Retry-After", fmt.Sprintf("%d", int(window.Seconds())))
			c.AbortWithStatusJSON(
				http.StatusTooManyRequests,
				model.ErrorResponse(429, "too many requests"),
			)
			return
		}

		c.Next()
	}
}

package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"easyload/config"
	"easyload/utils"

	"github.com/gin-gonic/gin"
)

// RateLimit 基于Redis的IP限流中间件
func RateLimit(prefix string, maxRequests int, duration time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := utils.GetClientIP(c)
		key := fmt.Sprintf("rate_limit:%s:%s", prefix, ip)

		ctx := context.Background()
		count, err := config.RDB.Incr(ctx, key).Result()
		if err != nil {
			c.Next()
			return
		}

		if count == 1 {
			config.RDB.Expire(ctx, key, duration)
		}

		if count > int64(maxRequests) {
			utils.FailWithStatus(c, http.StatusTooManyRequests, 429, "请求过于频繁，请稍后再试")
			c.Abort()
			return
		}

		c.Next()
	}
}

// DownloadRateLimit 下载专用限流
func DownloadRateLimit() gin.HandlerFunc {
	return RateLimit("download", config.Cfg.Download.RateLimitPerMin, time.Minute)
}

// LoginRateLimit 登录限流 - 每分钟5次
func LoginRateLimit() gin.HandlerFunc {
	return RateLimit("login", 5, time.Minute)
}

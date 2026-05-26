package middleware

import (
	"context"

	"easyload/config"
	"easyload/utils"

	"github.com/gin-gonic/gin"
)

// IPBlacklist IP黑名单检查中间件
func IPBlacklist() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := utils.GetClientIP(c)

		// 检查Redis黑名单缓存
		ctx := context.Background()
		exists, err := config.RDB.SIsMember(ctx, "ip_blacklist", ip).Result()
		if err == nil && exists {
			utils.FailWithStatus(c, 403, 403, "访问被拒绝")
			c.Abort()
			return
		}

		c.Next()
	}
}

// CORS 跨域中间件
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization,Content-Type,X-Requested-With")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

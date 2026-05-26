package utils

import (
	"github.com/gin-gonic/gin"
	"strings"
)

// GetClientIP 获取客户端真实IP
func GetClientIP(c *gin.Context) string {
	ip := c.GetHeader("X-Real-IP")
	if ip == "" {
		ip = c.GetHeader("X-Forwarded-For")
		if ip != "" {
			ip = strings.Split(ip, ",")[0]
		}
	}
	if ip == "" {
		ip = c.ClientIP()
	}
	return strings.TrimSpace(ip)
}

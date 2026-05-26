package api

import (
	"easyload/middleware"
	"easyload/websocket"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// 全局中间件
	r.Use(middleware.CORS())
	r.Use(middleware.IPBlacklist())

	// 静态文件服务 - 下载目录
	r.Static("/downloads", "./downloads")

	// WebSocket
	r.GET("/ws", websocket.HandleWebSocket)

	// ===== 前台公开API =====
	public := r.Group("/api/public")
	{
		toolAPI := NewToolAPI()
		catAPI := NewCategoryAPI()

		public.GET("/tools", toolAPI.PublicList)
		public.GET("/tools/:id", toolAPI.PublicDetail)
		public.GET("/tools/search", toolAPI.Search)
		public.GET("/categories/tree", catAPI.GetTree)
		public.GET("/categories", catAPI.ListFlat)
		public.GET("/download/token/:version_id", toolAPI.GetDownloadToken)
		public.GET("/download/file", toolAPI.Download)
	}

	// ===== 后台管理API =====
	admin := r.Group("/api/admin")
	{
		adminAPI := NewAdminAPI()
		captchaAPI := NewCaptchaAPI()
		admin.GET("/captcha", captchaAPI.Generate)
		admin.POST("/login", middleware.LoginRateLimit(), adminAPI.Login)
	}

	// 需要鉴权的后台API
	auth := r.Group("/api/admin")
	auth.Use(middleware.Auth())
	{
		adminAPI := NewAdminAPI()
		toolAPI := NewToolAPI()
		catAPI := NewCategoryAPI()
		dashAPI := NewDashboardAPI()

		// 管理员
		auth.GET("/info", adminAPI.GetInfo)
		auth.GET("/admins", adminAPI.List)
		auth.POST("/admins", adminAPI.Create)
		auth.DELETE("/admins/:id", adminAPI.Delete)
		auth.PUT("/admins/:id/password", adminAPI.UpdatePassword)

		// 分类管理
		auth.GET("/categories/tree", catAPI.GetTree)
		auth.GET("/categories", catAPI.ListFlat)
		auth.POST("/categories", catAPI.Create)
		auth.PUT("/categories/:id", catAPI.Update)
		auth.DELETE("/categories/:id", catAPI.Delete)

		// 工具管理
		auth.GET("/tools", toolAPI.List)
		auth.POST("/tools", toolAPI.Create)
		auth.PUT("/tools/:id", toolAPI.Update)
		auth.DELETE("/tools/:id", toolAPI.Delete)
		auth.PUT("/tools/:id/status", toolAPI.UpdateStatus)

		// 版本管理
		auth.GET("/tools/:id/versions", toolAPI.GetVersions)
		auth.DELETE("/versions/:version_id", toolAPI.DeleteVersion)
		auth.PUT("/versions/:version_id/status", toolAPI.UpdateVersionStatus)

		// 分片上传
		auth.GET("/upload/check", toolAPI.CheckFile)
		auth.GET("/upload/chunks", toolAPI.GetUploadedChunks)
		auth.POST("/upload/chunk", toolAPI.UploadChunk)
		auth.POST("/upload/merge", toolAPI.MergeChunks)

		// Dashboard
		auth.GET("/dashboard/stats", dashAPI.GetStats)
		auth.GET("/dashboard/traffic", dashAPI.GetTraffic)
		auth.GET("/dashboard/download-top", dashAPI.GetDownloadTop)
		auth.GET("/dashboard/recent-tools", dashAPI.GetRecentTools)
		auth.GET("/dashboard/recent-logs", dashAPI.GetRecentLogs)
		auth.GET("/dashboard/system", dashAPI.GetSystemInfo)

		// 安全管理
		auth.GET("/blacklist", dashAPI.GetBlacklist)
		auth.POST("/blacklist", dashAPI.AddBlacklist)
		auth.DELETE("/blacklist/:ip", dashAPI.RemoveBlacklist)
		auth.GET("/high-frequency-ips", dashAPI.GetHighFrequencyIPs)
	}

	return r
}

package api

import (
	"easyload/service"
	"easyload/utils"

	"github.com/gin-gonic/gin"
)

type DashboardAPI struct {
	dashSvc *service.DashboardService
	logSvc  *service.LogService
	toolSvc *service.ToolService
}

func NewDashboardAPI() *DashboardAPI {
	return &DashboardAPI{
		dashSvc: service.NewDashboardService(),
		logSvc:  service.NewLogService(),
		toolSvc: service.NewToolService(),
	}
}

// GetStats 核心统计卡片
func (a *DashboardAPI) GetStats(c *gin.Context) {
	stats := a.dashSvc.GetStats()
	logStats := a.logSvc.GetDashboardStats()
	for k, v := range logStats {
		stats[k] = v
	}
	utils.Success(c, stats)
}

// GetTraffic 流量统计
func (a *DashboardAPI) GetTraffic(c *gin.Context) {
	rangeType := c.DefaultQuery("range", "24h")
	data := a.dashSvc.GetTrafficStats(rangeType)
	utils.Success(c, data)
}

// GetDownloadTop 下载排行
func (a *DashboardAPI) GetDownloadTop(c *gin.Context) {
	tools, err := a.toolSvc.GetDownloadTop(10)
	if err != nil {
		utils.Fail(c, 500, "查询失败")
		return
	}
	utils.Success(c, tools)
}

// GetRecentTools 最近上传
func (a *DashboardAPI) GetRecentTools(c *gin.Context) {
	tools, err := a.toolSvc.GetRecentTools(10)
	if err != nil {
		utils.Fail(c, 500, "查询失败")
		return
	}
	utils.Success(c, tools)
}

// GetRecentLogs 最近日志
func (a *DashboardAPI) GetRecentLogs(c *gin.Context) {
	logs, err := a.logSvc.GetRecentLogs(50)
	if err != nil {
		utils.Fail(c, 500, "查询失败")
		return
	}
	utils.Success(c, logs)
}

// GetSystemInfo 系统监控
func (a *DashboardAPI) GetSystemInfo(c *gin.Context) {
	info := a.dashSvc.GetSystemInfo()
	utils.Success(c, info)
}

// GetBlacklist 黑名单列表
func (a *DashboardAPI) GetBlacklist(c *gin.Context) {
	list, err := a.logSvc.GetBlacklist()
	if err != nil {
		utils.Fail(c, 500, "查询失败")
		return
	}
	utils.Success(c, list)
}

// AddBlacklist 添加黑名单
func (a *DashboardAPI) AddBlacklist(c *gin.Context) {
	var req struct {
		IP     string `json:"ip" binding:"required"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	if err := a.logSvc.AddToBlacklist(req.IP, req.Reason, false); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}

	utils.SuccessMsg(c, "添加成功")
}

// RemoveBlacklist 移除黑名单
func (a *DashboardAPI) RemoveBlacklist(c *gin.Context) {
	ip := c.Param("ip")
	if ip == "" {
		utils.Fail(c, 400, "参数错误")
		return
	}

	if err := a.logSvc.RemoveFromBlacklist(ip); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}

	utils.SuccessMsg(c, "移除成功")
}

// GetHighFrequencyIPs 高频下载IP
func (a *DashboardAPI) GetHighFrequencyIPs(c *gin.Context) {
	logs, err := a.logSvc.GetHighFrequencyIPs(24, 10)
	if err != nil {
		utils.Fail(c, 500, "查询失败")
		return
	}
	utils.Success(c, logs)
}

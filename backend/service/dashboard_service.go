package service

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"easyload/config"
	"easyload/model"
)

type DashboardService struct{}

func NewDashboardService() *DashboardService {
	return &DashboardService{}
}

// GetStats 获取核心统计
func (s *DashboardService) GetStats() map[string]interface{} {
	stats := make(map[string]interface{})

	// 分类数量
	catService := NewCategoryService()
	stats["category_count"] = catService.Count()

	// 工具数量
	toolService := NewToolService()
	stats["tool_count"] = toolService.toolRepo.Count()

	// 版本数量
	stats["version_count"] = toolService.versionRepo.Count()

	// 总下载次数
	var totalDownloads int64
	config.DB.Model(&model.Version{}).Select("COALESCE(SUM(download_count), 0)").Scan(&totalDownloads)
	stats["total_downloads"] = totalDownloads

	// 存储空间
	stats["storage_size"] = toolService.GetStorageSize()

	// 当前在线下载数
	ctx := context.Background()
	onlineCount, _ := config.RDB.Get(ctx, "online_downloads").Int64()
	stats["online_downloads"] = onlineCount

	return stats
}

// GetTrafficStats 获取流量统计
func (s *DashboardService) GetTrafficStats(rangeType string) []map[string]interface{} {
	ctx := context.Background()
	var result []map[string]interface{}

	now := time.Now()
	var points []time.Time
	var format string

	switch rangeType {
	case "1h":
		// 最近1小时，秒级
		for i := 3599; i >= 0; i -= 10 {
			points = append(points, now.Add(-time.Duration(i)*time.Second))
		}
		format = "15:04:05"
	case "24h":
		// 最近24小时，10秒级
		for i := 8639; i >= 0; i -= 60 {
			points = append(points, now.Add(-time.Duration(i)*time.Second))
		}
		format = "15:04"
	case "7d":
		// 最近7天，分钟级
		for i := 10079; i >= 0; i -= 10 {
			points = append(points, now.Add(-time.Duration(i)*time.Minute))
		}
		format = "01-02 15:04"
	case "30d":
		// 最近30天，小时级
		for i := 719; i >= 0; i-- {
			points = append(points, now.Add(-time.Duration(i)*time.Hour))
		}
		format = "01-02 15:00"
	default:
		return result
	}

	for _, t := range points {
		ts := t.Unix()
		download, _ := config.RDB.Get(ctx, fmt.Sprintf("traffic:download:%d", ts)).Int64()
		upload, _ := config.RDB.Get(ctx, fmt.Sprintf("traffic:upload:%d", ts)).Int64()
		result = append(result, map[string]interface{}{
			"time":     t.Format(format),
			"download": download,
			"upload":   upload,
			"total":    download + upload,
		})
	}

	return result
}

// GetSystemInfo 获取系统监控信息
func (s *DashboardService) GetSystemInfo() map[string]interface{} {
	info := make(map[string]interface{})

	// CPU和内存
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	info["cpu_count"] = runtime.NumCPU()
	info["mem_alloc"] = fmt.Sprintf("%.2f GB", float64(memStats.Alloc)/1024/1024/1024)
	info["mem_total"] = fmt.Sprintf("%.2f GB", float64(memStats.Sys)/1024/1024/1024)
	info["goroutine_count"] = runtime.NumGoroutine()

	// Redis状态
	ctx := context.Background()
	redisInfo, err := config.RDB.Info(ctx).Result()
	if err == nil {
		info["redis_status"] = "running"
	} else {
		info["redis_status"] = "error"
	}
	_ = redisInfo

	// MySQL状态
	sqlDB, err := config.DB.DB()
	if err == nil {
		if err := sqlDB.Ping(); err == nil {
			info["mysql_status"] = "running"
		} else {
			info["mysql_status"] = "error"
		}
	}

	// MongoDB状态
	if config.Mongo != nil {
		ctx2, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if err := config.Mongo.Client().Ping(ctx2, nil); err == nil {
			info["mongo_status"] = "running"
		} else {
			info["mongo_status"] = "error"
		}
	}

	return info
}

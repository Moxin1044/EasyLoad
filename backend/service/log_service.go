package service

import (
	"context"
	"time"

	"easyload/config"
	"easyload/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type LogService struct{}

func NewLogService() *LogService {
	return &LogService{}
}

// LogOperation 记录操作日志
func (s *LogService) LogOperation(adminID uint, adminName, operation, targetType, targetName, detail, ip string) {
	if config.Mongo == nil {
		return
	}
	log := model.OperationLog{
		AdminID:    adminID,
		AdminName:  adminName,
		Operation:  operation,
		TargetType: targetType,
		TargetName: targetName,
		Detail:     detail,
		IP:         ip,
		CreatedAt:  time.Now(),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	config.Mongo.Collection(log.CollectionName()).InsertOne(ctx, log)
}

// LogDownload 记录下载日志
func (s *LogService) LogDownload(toolID uint, toolName string, versionID uint, version, ip, userAgent, referer, status string, fileSize int64) {
	if config.Mongo == nil {
		return
	}
	log := model.DownloadLog{
		ToolID:    toolID,
		ToolName:  toolName,
		VersionID: versionID,
		Version:   version,
		IP:        ip,
		UserAgent: userAgent,
		Referer:   referer,
		Status:    status,
		FileSize:  fileSize,
		CreatedAt: time.Now(),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	config.Mongo.Collection(log.CollectionName()).InsertOne(ctx, log)
}

// LogLogin 记录登录日志
func (s *LogService) LogLogin(adminID uint, username, ip, userAgent string, success bool, reason string) {
	if config.Mongo == nil {
		return
	}
	log := model.LoginLog{
		AdminID:   adminID,
		Username:  username,
		IP:        ip,
		UserAgent: userAgent,
		Success:   success,
		Reason:    reason,
		CreatedAt: time.Now(),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	config.Mongo.Collection(log.CollectionName()).InsertOne(ctx, log)
}

// GetRecentLogs 获取最近操作日志
func (s *LogService) GetRecentLogs(limit int64) ([]model.OperationLog, error) {
	if config.Mongo == nil {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{"created_at", -1}}).SetLimit(limit)
	cursor, err := config.Mongo.Collection("operation_logs").Find(ctx, bson.D{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var logs []model.OperationLog
	cursor.All(ctx, &logs)
	return logs, nil
}

// GetRecentDownloadLogs 获取最近下载日志
func (s *LogService) GetRecentDownloadLogs(limit int64) ([]model.DownloadLog, error) {
	if config.Mongo == nil {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{"created_at", -1}}).SetLimit(limit)
	cursor, err := config.Mongo.Collection("download_logs").Find(ctx, bson.D{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var logs []model.DownloadLog
	cursor.All(ctx, &logs)
	return logs, nil
}

// AddToBlacklist 添加IP到黑名单
func (s *LogService) AddToBlacklist(ip, reason string, autoBlock bool) error {
	if config.Mongo == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	entry := model.IPBlacklist{
		IP:        ip,
		Reason:    reason,
		AutoBlock: autoBlock,
		CreatedAt: time.Now(),
	}
	_, err := config.Mongo.Collection("ip_blacklist").InsertOne(ctx, entry)

	// 同步到Redis缓存
	if err == nil {
		config.RDB.SAdd(context.Background(), "ip_blacklist", ip)
	}
	return err
}

// RemoveFromBlacklist 从黑名单移除IP
func (s *LogService) RemoveFromBlacklist(ip string) error {
	if config.Mongo == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := config.Mongo.Collection("ip_blacklist").DeleteOne(ctx, bson.M{"ip": ip})
	// 同步Redis
	config.RDB.SRem(context.Background(), "ip_blacklist", ip)
	return err
}

// GetBlacklist 获取黑名单列表
func (s *LogService) GetBlacklist() ([]model.IPBlacklist, error) {
	if config.Mongo == nil {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{"created_at", -1}})
	cursor, err := config.Mongo.Collection("ip_blacklist").Find(ctx, bson.D{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var list []model.IPBlacklist
	cursor.All(ctx, &list)
	return list, nil
}

// GetHighFrequencyIPs 获取高频下载IP
func (s *LogService) GetHighFrequencyIPs(hours int, limit int64) ([]model.DownloadLog, error) {
	if config.Mongo == nil {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	since := time.Now().Add(-time.Duration(hours) * time.Hour)
	pipeline := []bson.M{
		{"$match": bson.M{"created_at": bson.M{"$gte": since}}},
		{"$group": bson.M{
			"_id":   "$ip",
			"count": bson.M{"$sum": 1},
		}},
		{"$sort": bson.M{"count": -1}},
		{"$limit": limit},
	}
	cursor, err := config.Mongo.Collection("download_logs").Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []struct {
		ID    string `bson:"_id"`
		Count int64  `bson:"count"`
	}
	cursor.All(ctx, &results)

	// 转换为DownloadLog格式
	var logs []model.DownloadLog
	for _, r := range results {
		logs = append(logs, model.DownloadLog{IP: r.ID})
	}
	return logs, nil
}

// GetDashboardStats 获取Dashboard统计
func (s *LogService) GetDashboardStats() map[string]interface{} {
	stats := make(map[string]interface{})

	if config.Mongo != nil {
		ctx := context.Background()

		// 今日下载次数
		todayStart := time.Now().Truncate(24 * time.Hour)
		count, _ := config.Mongo.Collection("download_logs").CountDocuments(ctx, bson.M{
			"created_at": bson.M{"$gte": todayStart},
		})
		stats["today_downloads"] = count

		// 今日上传次数
		opCount, _ := config.Mongo.Collection("operation_logs").CountDocuments(ctx, bson.M{
			"created_at": bson.M{"$gte": todayStart},
			"operation":  bson.M{"$in": []string{"UPLOAD_TOOL", "UPLOAD_VERSION"}},
		})
		stats["today_uploads"] = opCount

		// 黑名单IP数量
		blackCount, _ := config.Mongo.Collection("ip_blacklist").CountDocuments(ctx, bson.M{})
		stats["blacklist_count"] = blackCount
	}

	return stats
}

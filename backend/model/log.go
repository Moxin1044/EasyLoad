package model

import "time"

// OperationLog 操作日志 (MongoDB)
type OperationLog struct {
	AdminID    uint      `json:"admin_id" bson:"admin_id"`
	AdminName  string    `json:"admin_name" bson:"admin_name"`
	Operation  string    `json:"operation" bson:"operation"`
	TargetType string    `json:"target_type" bson:"target_type"`
	TargetName string    `json:"target_name" bson:"target_name"`
	Detail     string    `json:"detail" bson:"detail"`
	IP         string    `json:"ip" bson:"ip"`
	CreatedAt  time.Time `json:"created_at" bson:"created_at"`
}

func (OperationLog) CollectionName() string {
	return "operation_logs"
}

// DownloadLog 下载日志 (MongoDB)
type DownloadLog struct {
	ToolID      uint      `json:"tool_id" bson:"tool_id"`
	ToolName    string    `json:"tool_name" bson:"tool_name"`
	VersionID   uint      `json:"version_id" bson:"version_id"`
	Version     string    `json:"version" bson:"version"`
	IP          string    `json:"ip" bson:"ip"`
	UserAgent   string    `json:"user_agent" bson:"user_agent"`
	Referer     string    `json:"referer" bson:"referer"`
	Status      string    `json:"status" bson:"status"` // success, failed, blocked
	FileSize    int64     `json:"file_size" bson:"file_size"`
	Duration    int64     `json:"duration" bson:"duration"` // 下载耗时(ms)
	CreatedAt   time.Time `json:"created_at" bson:"created_at"`
}

func (DownloadLog) CollectionName() string {
	return "download_logs"
}

// LoginLog 登录日志 (MongoDB)
type LoginLog struct {
	AdminID   uint      `json:"admin_id" bson:"admin_id"`
	Username  string    `json:"username" bson:"username"`
	IP        string    `json:"ip" bson:"ip"`
	UserAgent string    `json:"user_agent" bson:"user_agent"`
	Success   bool      `json:"success" bson:"success"`
	Reason    string    `json:"reason" bson:"reason"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
}

func (LoginLog) CollectionName() string {
	return "login_logs"
}

// IPBlacklist IP黑名单 (MongoDB)
type IPBlacklist struct {
	IP        string    `json:"ip" bson:"ip"`
	Reason    string    `json:"reason" bson:"reason"`
	AutoBlock bool      `json:"auto_block" bson:"auto_block"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
}

func (IPBlacklist) CollectionName() string {
	return "ip_blacklist"
}

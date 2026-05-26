package model

import (
	"time"

	"gorm.io/gorm"
)

// Tool 工具资源模型
type Tool struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	CategoryID  uint           `json:"category_id" gorm:"index;not null"`
	Name        string         `json:"name" gorm:"size:200;not null;index"`
	Icon        string         `json:"icon" gorm:"size:255"`
	Description string         `json:"description" gorm:"type:text"`
	Tags        string         `json:"tags" gorm:"size:500"` // JSON数组存储
	Screenshots string         `json:"screenshots" gorm:"type:text"` // JSON数组存储
	VideoURL    string         `json:"video_url" gorm:"size:500"`
	Status      int            `json:"status" gorm:"default:1;index"` // 1=上架 0=下架
	DownloadCount int64        `json:"download_count" gorm:"default:0"`
	Sort        int            `json:"sort" gorm:"default:0"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	Category    Category       `json:"category" gorm:"foreignKey:CategoryID"`
	Versions    []Version      `json:"versions" gorm:"foreignKey:ToolID"`
}

func (Tool) TableName() string {
	return "tools"
}

// Version 版本模型
type Version struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	ToolID      uint           `json:"tool_id" gorm:"index;not null"`
	Version     string         `json:"version" gorm:"size:50;not null"`
	FilePath    string         `json:"file_path" gorm:"size:500"`
	FileSize    int64          `json:"file_size"`
	MD5         string         `json:"md5" gorm:"size:32"`
	SHA256      string         `json:"sha256" gorm:"size:64"`
	ChangeLog   string         `json:"change_log" gorm:"type:text"`
	Status      int            `json:"status" gorm:"default:1;index"` // 1=上架 0=下架
	DownloadCount int64        `json:"download_count" gorm:"default:0"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	Tool        Tool           `json:"tool" gorm:"foreignKey:ToolID"`
}

func (Version) TableName() string {
	return "versions"
}

// UploadChunk 分片上传记录
type UploadChunk struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	FileMD5    string    `json:"file_md5" gorm:"size:32;index;not null"`
	ChunkIndex int       `json:"chunk_index"`
	ChunkMD5   string    `json:"chunk_md5" gorm:"size:32"`
	ChunkPath  string    `json:"chunk_path" gorm:"size:500"`
	TotalChunks int      `json:"total_chunks"`
	FileName   string    `json:"file_name" gorm:"size:255"`
	FileSize   int64     `json:"file_size"`
	CreatedAt  time.Time `json:"created_at"`
}

func (UploadChunk) TableName() string {
	return "upload_chunks"
}

// SystemConfig 系统配置
type SystemConfig struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Key       string    `json:"key" gorm:"uniqueIndex;size:100;not null"`
	Value     string    `json:"value" gorm:"type:text"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (SystemConfig) TableName() string {
	return "system_configs"
}

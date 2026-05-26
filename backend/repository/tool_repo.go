package repository

import (
	"easyload/config"
	"easyload/model"

	"gorm.io/gorm"
)

type ToolRepo struct{}

func NewToolRepo() *ToolRepo {
	return &ToolRepo{}
}

func (r *ToolRepo) Create(tool *model.Tool) error {
	return config.DB.Create(tool).Error
}

func (r *ToolRepo) GetByID(id uint) (*model.Tool, error) {
	var tool model.Tool
	err := config.DB.Preload("Category").Preload("Versions", func(db *gorm.DB) *gorm.DB {
		return db.Where("status = 1").Order("created_at DESC")
	}).First(&tool, id).Error
	return &tool, err
}

func (r *ToolRepo) Update(tool *model.Tool) error {
	return config.DB.Save(tool).Error
}

func (r *ToolRepo) Delete(id uint) error {
	return config.DB.Delete(&model.Tool{}, id).Error
}

func (r *ToolRepo) List(page, size int, categoryID uint, keyword string, status int) ([]model.Tool, int64, error) {
	var tools []model.Tool
	var total int64
	db := config.DB.Model(&model.Tool{})

	if categoryID > 0 {
		db = db.Where("category_id = ?", categoryID)
	}
	if keyword != "" {
		db = db.Where("name LIKE ?", "%"+keyword+"%")
	}
	if status >= 0 {
		db = db.Where("status = ?", status)
	}

	db.Count(&total)
	err := db.Preload("Category").Offset((page - 1) * size).Limit(size).
		Order("sort ASC, created_at DESC").Find(&tools).Error
	return tools, total, err
}

// ListPublished 前台-已上架工具列表
func (r *ToolRepo) ListPublished(page, size int, categoryID uint, keyword string) ([]model.Tool, int64, error) {
	var tools []model.Tool
	var total int64
	db := config.DB.Model(&model.Tool{}).Where("status = 1")

	if categoryID > 0 {
		// 获取该分类及所有子分类ID
		var catIDs []uint
		catIDs = append(catIDs, categoryID)
		var children []model.Category
		config.DB.Where("parent_id = ?", categoryID).Find(&children)
		for _, c := range children {
			catIDs = append(catIDs, c.ID)
		}
		db = db.Where("category_id IN ?", catIDs)
	}
	if keyword != "" {
		db = db.Where("name LIKE ? OR tags LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	db.Count(&total)
	err := db.Preload("Category").Offset((page - 1) * size).Limit(size).
		Order("sort ASC, download_count DESC, created_at DESC").Find(&tools).Error
	return tools, total, err
}

// IncrementDownload 增加下载计数
func (r *ToolRepo) IncrementDownload(toolID uint) {
	config.DB.Model(&model.Tool{}).Where("id = ?", toolID).
		UpdateColumn("download_count", gorm.Expr("download_count + 1"))
}

// GetDownloadTop 获取下载排行
func (r *ToolRepo) GetDownloadTop(limit int) ([]model.Tool, error) {
	var tools []model.Tool
	err := config.DB.Where("status = 1").Order("download_count DESC").Limit(limit).Find(&tools).Error
	return tools, err
}

// Count 统计工具数量
func (r *ToolRepo) Count() int64 {
	var count int64
	config.DB.Model(&model.Tool{}).Count(&count)
	return count
}

package model

import (
	"time"

	"gorm.io/gorm"
)

// Category 分类模型 - 支持无限级分类
type Category struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	ParentID  uint           `json:"parent_id" gorm:"default:0;index"`
	Name      string         `json:"name" gorm:"size:100;not null"`
	Icon      string         `json:"icon" gorm:"size:255"`
	Sort      int            `json:"sort" gorm:"default:0"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Children  []Category     `json:"children" gorm:"-"`
	Tools     []Tool         `json:"tools" gorm:"foreignKey:CategoryID"`
}

func (Category) TableName() string {
	return "categories"
}

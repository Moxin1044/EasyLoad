package repository

import (
	"easyload/config"
	"easyload/model"
)

type CategoryRepo struct{}

func NewCategoryRepo() *CategoryRepo {
	return &CategoryRepo{}
}

func (r *CategoryRepo) Create(cat *model.Category) error {
	return config.DB.Create(cat).Error
}

func (r *CategoryRepo) GetByID(id uint) (*model.Category, error) {
	var cat model.Category
	err := config.DB.First(&cat, id).Error
	return &cat, err
}

func (r *CategoryRepo) Update(cat *model.Category) error {
	return config.DB.Save(cat).Error
}

func (r *CategoryRepo) Delete(id uint) error {
	// 检查是否有子分类
	var count int64
	config.DB.Model(&model.Category{}).Where("parent_id = ?", id).Count(&count)
	if count > 0 {
		return ErrHasChildren
	}
	// 检查是否有关联工具
	config.DB.Model(&model.Tool{}).Where("category_id = ?", id).Count(&count)
	if count > 0 {
		return ErrHasTools
	}
	return config.DB.Delete(&model.Category{}, id).Error
}

func (r *CategoryRepo) ListAll() ([]model.Category, error) {
	var cats []model.Category
	err := config.DB.Order("sort ASC, id ASC").Find(&cats).Error
	return cats, err
}

func (r *CategoryRepo) GetByParentID(parentID uint) ([]model.Category, error) {
	var cats []model.Category
	err := config.DB.Where("parent_id = ?", parentID).Order("sort ASC, id ASC").Find(&cats).Error
	return cats, err
}

// 错误定义
var (
	ErrHasChildren = &repoError{"该分类下存在子分类，无法删除"}
	ErrHasTools    = &repoError{"该分类下存在工具，无法删除"}
)

type repoError struct {
	msg string
}

func (e *repoError) Error() string {
	return e.msg
}

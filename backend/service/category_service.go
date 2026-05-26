package service

import (
	"easyload/model"
	"easyload/repository"
)

type CategoryService struct {
	repo *repository.CategoryRepo
}

func NewCategoryService() *CategoryService {
	return &CategoryService{repo: repository.NewCategoryRepo()}
}

// Create 创建分类
func (s *CategoryService) Create(parentID uint, name, icon string, sort int) error {
	cat := &model.Category{
		ParentID: parentID,
		Name:     name,
		Icon:     icon,
		Sort:     sort,
	}
	return s.repo.Create(cat)
}

// Update 更新分类
func (s *CategoryService) Update(id uint, parentID uint, name, icon string, sort int) error {
	cat, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	cat.ParentID = parentID
	cat.Name = name
	cat.Icon = icon
	cat.Sort = sort
	return s.repo.Update(cat)
}

// Delete 删除分类
func (s *CategoryService) Delete(id uint) error {
	return s.repo.Delete(id)
}

// GetTree 获取分类树
func (s *CategoryService) GetTree() ([]model.Category, error) {
	cats, err := s.repo.ListAll()
	if err != nil {
		return nil, err
	}
	return buildTree(cats, 0), nil
}

// buildTree 递归构建分类树
func buildTree(cats []model.Category, parentID uint) []model.Category {
	var tree []model.Category
	for _, cat := range cats {
		if cat.ParentID == parentID {
			cat.Children = buildTree(cats, cat.ID)
			tree = append(tree, cat)
		}
	}
	return tree
}

// ListFlat 获取扁平分类列表
func (s *CategoryService) ListFlat() ([]model.Category, error) {
	return s.repo.ListAll()
}

// Count 分类数量
func (s *CategoryService) Count() int64 {
	cats, _ := s.repo.ListAll()
	return int64(len(cats))
}

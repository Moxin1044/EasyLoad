package repository

import (
	"easyload/config"
	"easyload/model"
)

type AdminRepo struct{}

func NewAdminRepo() *AdminRepo {
	return &AdminRepo{}
}

func (r *AdminRepo) Create(admin *model.Admin) error {
	return config.DB.Create(admin).Error
}

func (r *AdminRepo) GetByID(id uint) (*model.Admin, error) {
	var admin model.Admin
	err := config.DB.First(&admin, id).Error
	return &admin, err
}

func (r *AdminRepo) GetByUsername(username string) (*model.Admin, error) {
	var admin model.Admin
	err := config.DB.Where("username = ?", username).First(&admin).Error
	return &admin, err
}

func (r *AdminRepo) List(page, size int) ([]model.Admin, int64, error) {
	var admins []model.Admin
	var total int64
	config.DB.Model(&model.Admin{}).Count(&total)
	err := config.DB.Offset((page - 1) * size).Limit(size).Find(&admins).Error
	return admins, total, err
}

func (r *AdminRepo) Delete(id uint) error {
	return config.DB.Delete(&model.Admin{}, id).Error
}

func (r *AdminRepo) UpdatePassword(id uint, password string) error {
	return config.DB.Model(&model.Admin{}).Where("id = ?", id).Update("password", password).Error
}

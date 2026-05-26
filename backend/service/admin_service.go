package service

import (
	"errors"

	"easyload/model"
	"easyload/repository"
	"easyload/utils"

	"golang.org/x/crypto/bcrypt"
)

type AdminService struct {
	repo *repository.AdminRepo
}

func NewAdminService() *AdminService {
	return &AdminService{repo: repository.NewAdminRepo()}
}

// Login 管理员登录
func (s *AdminService) Login(username, password string) (*model.Admin, string, error) {
	admin, err := s.repo.GetByUsername(username)
	if err != nil {
		return nil, "", errors.New("用户名或密码错误")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(password)); err != nil {
		return nil, "", errors.New("用户名或密码错误")
	}

	token, err := utils.GenerateToken(admin.ID, admin.Username)
	if err != nil {
		return nil, "", errors.New("Token生成失败")
	}

	return admin, token, nil
}

// Create 创建管理员
func (s *AdminService) Create(username, password, nickname string) error {
	// 检查用户名是否已存在
	_, err := s.repo.GetByUsername(username)
	if err == nil {
		return errors.New("用户名已存在")
	}

	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("密码加密失败")
	}

	admin := &model.Admin{
		Username: username,
		Password: string(hashedPwd),
		Nickname: nickname,
	}
	return s.repo.Create(admin)
}

// List 管理员列表
func (s *AdminService) List(page, size int) ([]model.Admin, int64, error) {
	return s.repo.List(page, size)
}

// Delete 删除管理员
func (s *AdminService) Delete(id uint) error {
	return s.repo.Delete(id)
}

// UpdatePassword 修改密码
func (s *AdminService) UpdatePassword(id uint, newPassword string) error {
	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("密码加密失败")
	}
	return s.repo.UpdatePassword(id, string(hashedPwd))
}

// InitDefaultAdmin 初始化默认管理员
func (s *AdminService) InitDefaultAdmin() {
	_, err := s.repo.GetByUsername("admin")
	if err != nil {
		hashedPwd, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		admin := &model.Admin{
			Username: "admin",
			Password: string(hashedPwd),
			Nickname: "超级管理员",
		}
		s.repo.Create(admin)
	}
}

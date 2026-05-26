package repository

import (
	"easyload/config"
	"easyload/model"

	"gorm.io/gorm"
)

type VersionRepo struct{}

func NewVersionRepo() *VersionRepo {
	return &VersionRepo{}
}

func (r *VersionRepo) Create(v *model.Version) error {
	return config.DB.Create(v).Error
}

func (r *VersionRepo) GetByID(id uint) (*model.Version, error) {
	var v model.Version
	err := config.DB.Preload("Tool").First(&v, id).Error
	return &v, err
}

func (r *VersionRepo) GetByToolID(toolID uint) ([]model.Version, error) {
	var versions []model.Version
	err := config.DB.Where("tool_id = ?", toolID).Order("created_at DESC").Find(&versions).Error
	return versions, err
}

func (r *VersionRepo) Delete(id uint) error {
	return config.DB.Delete(&model.Version{}, id).Error
}

func (r *VersionRepo) UpdateStatus(id uint, status int) error {
	return config.DB.Model(&model.Version{}).Where("id = ?", id).Update("status", status).Error
}

func (r *VersionRepo) IncrementDownload(versionID uint) {
	config.DB.Model(&model.Version{}).Where("id = ?", versionID).
		UpdateColumn("download_count", gorm.Expr("download_count + 1"))
}

func (r *VersionRepo) Count() int64 {
	var count int64
	config.DB.Model(&model.Version{}).Count(&count)
	return count
}

// UploadChunk相关
type UploadChunkRepo struct{}

func NewUploadChunkRepo() *UploadChunkRepo {
	return &UploadChunkRepo{}
}

func (r *UploadChunkRepo) Create(chunk *model.UploadChunk) error {
	return config.DB.Create(chunk).Error
}

func (r *UploadChunkRepo) GetByFileMD5(fileMD5 string) ([]model.UploadChunk, error) {
	var chunks []model.UploadChunk
	err := config.DB.Where("file_md5 = ?", fileMD5).Find(&chunks).Error
	return chunks, err
}

func (r *UploadChunkRepo) GetFileRecord(fileMD5 string) (*model.UploadChunk, error) {
	var chunk model.UploadChunk
	err := config.DB.Where("file_md5 = ? AND chunk_index = 0", fileMD5).First(&chunk).Error
	return &chunk, err
}

func (r *UploadChunkRepo) DeleteByFileMD5(fileMD5 string) error {
	return config.DB.Where("file_md5 = ?", fileMD5).Delete(&model.UploadChunk{}).Error
}

func (r *UploadChunkRepo) CountByFileMD5(fileMD5 string) (int64, error) {
	var count int64
	err := config.DB.Model(&model.UploadChunk{}).Where("file_md5 = ?", fileMD5).Count(&count).Error
	return count, err
}

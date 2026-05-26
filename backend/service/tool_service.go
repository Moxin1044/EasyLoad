package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"easyload/config"
	"easyload/model"
	"easyload/repository"
	"easyload/utils"

	"gorm.io/gorm"
)

type ToolService struct {
	toolRepo    *repository.ToolRepo
	versionRepo *repository.VersionRepo
	chunkRepo   *repository.UploadChunkRepo
}

func NewToolService() *ToolService {
	return &ToolService{
		toolRepo:    repository.NewToolRepo(),
		versionRepo: repository.NewVersionRepo(),
		chunkRepo:   repository.NewUploadChunkRepo(),
	}
}

// Create 创建工具
func (s *ToolService) Create(tool *model.Tool) error {
	return s.toolRepo.Create(tool)
}

// Update 更新工具
func (s *ToolService) Update(tool *model.Tool) error {
	return s.toolRepo.Update(tool)
}

// Delete 删除工具
func (s *ToolService) Delete(id uint) error {
	// 删除关联版本文件
	versions, _ := s.versionRepo.GetByToolID(id)
	for _, v := range versions {
		if v.FilePath != "" {
			os.Remove(v.FilePath)
		}
	}
	return s.toolRepo.Delete(id)
}

// GetByID 获取工具详情
func (s *ToolService) GetByID(id uint) (*model.Tool, error) {
	return s.toolRepo.GetByID(id)
}

// List 后台工具列表
func (s *ToolService) List(page, size int, categoryID uint, keyword string, status int) ([]model.Tool, int64, error) {
	return s.toolRepo.List(page, size, categoryID, keyword, status)
}

// ListPublished 前台已发布工具列表
func (s *ToolService) ListPublished(page, size int, categoryID uint, keyword string) ([]model.Tool, int64, error) {
	return s.toolRepo.ListPublished(page, size, categoryID, keyword)
}

// UpdateStatus 上下架工具
func (s *ToolService) UpdateStatus(id uint, status int) error {
	tool, err := s.toolRepo.GetByID(id)
	if err != nil {
		return err
	}
	tool.Status = status
	return s.toolRepo.Update(tool)
}

// CreateVersion 创建版本
func (s *ToolService) CreateVersion(v *model.Version) error {
	return s.versionRepo.Create(v)
}

// GetVersions 获取工具的所有版本
func (s *ToolService) GetVersions(toolID uint) ([]model.Version, error) {
	return s.versionRepo.GetByToolID(toolID)
}

// DeleteVersion 删除版本
func (s *ToolService) DeleteVersion(id uint) error {
	v, err := s.versionRepo.GetByID(id)
	if err != nil {
		return err
	}
	if v.FilePath != "" {
		os.Remove(v.FilePath)
	}
	return s.versionRepo.Delete(id)
}

// UpdateVersionStatus 版本上下架
func (s *ToolService) UpdateVersionStatus(id uint, status int) error {
	return s.versionRepo.UpdateStatus(id, status)
}

// GetVersionByID 获取版本信息
func (s *ToolService) GetVersionByID(id uint) (*model.Version, error) {
	return s.versionRepo.GetByID(id)
}

// CheckFileExists 秒传检查
func (s *ToolService) CheckFileExists(fileMD5 string) (bool, *model.Version, error) {
	// 在版本表中查找相同MD5的文件
	var version model.Version
	err := config.DB.Where("md5 = ?", fileMD5).First(&version).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil, nil
		}
		return false, nil, err
	}
	return true, &version, nil
}

// UploadChunk 分片上传
func (s *ToolService) UploadChunk(fileMD5 string, chunkIndex, totalChunks int, chunkMD5 string, chunkData []byte, fileName string, fileSize int64) error {
	// 创建分片存储目录
	chunkDir := filepath.Join(config.Cfg.Storage.Path, ".chunks", fileMD5)
	os.MkdirAll(chunkDir, 0755)

	// 保存分片文件
	chunkPath := filepath.Join(chunkDir, strconv.Itoa(chunkIndex))
	if err := os.WriteFile(chunkPath, chunkData, 0644); err != nil {
		return err
	}

	// 记录分片信息
	chunk := &model.UploadChunk{
		FileMD5:     fileMD5,
		ChunkIndex:  chunkIndex,
		ChunkMD5:    chunkMD5,
		ChunkPath:   chunkPath,
		TotalChunks: totalChunks,
		FileName:    fileName,
		FileSize:    fileSize,
	}
	return s.chunkRepo.Create(chunk)
}

// GetUploadedChunks 获取已上传的分片列表
func (s *ToolService) GetUploadedChunks(fileMD5 string) ([]int, error) {
	chunks, err := s.chunkRepo.GetByFileMD5(fileMD5)
	if err != nil {
		return nil, err
	}
	var indices []int
	for _, c := range chunks {
		indices = append(indices, c.ChunkIndex)
	}
	return indices, nil
}

// MergeChunks 合并分片
func (s *ToolService) MergeChunks(toolID uint, version, fileMD5, fileName string, fileSize int64) (*model.Version, error) {
	chunks, err := s.chunkRepo.GetByFileMD5(fileMD5)
	if err != nil {
		return nil, err
	}

	// 获取工具信息用于构建存储路径
	tool, err := s.toolRepo.GetByID(toolID)
	if err != nil {
		return nil, err
	}

	// 构建目标路径: 分类/工具名称/版本号/
	saveDir := filepath.Join(config.Cfg.Storage.Path, tool.Category.Name, tool.Name, version)
	os.MkdirAll(saveDir, 0755)

	targetPath := filepath.Join(saveDir, fileName)
	targetFile, err := os.Create(targetPath)
	if err != nil {
		return nil, err
	}
	defer targetFile.Close()

	// 按分片序号合并
	for i := 0; i < len(chunks); i++ {
		for _, chunk := range chunks {
			if chunk.ChunkIndex == i {
				data, err := os.ReadFile(chunk.ChunkPath)
				if err != nil {
					return nil, err
				}
				targetFile.Write(data)
				break
			}
		}
	}

	// 计算合并后文件MD5和SHA256
	md5Hash, _ := utils.FileMD5(targetPath)
	sha256Hash, _ := utils.FileSHA256(targetPath)

	// 创建版本记录
	v := &model.Version{
		ToolID:        toolID,
		Version:       version,
		FilePath:      targetPath,
		FileSize:      fileSize,
		MD5:           md5Hash,
		SHA256:        sha256Hash,
		Status:        1,
		DownloadCount: 0,
	}

	if err := s.versionRepo.Create(v); err != nil {
		return nil, err
	}

	// 清理分片
	chunkDir := filepath.Join(config.Cfg.Storage.Path, ".chunks", fileMD5)
	os.RemoveAll(chunkDir)
	s.chunkRepo.DeleteByFileMD5(fileMD5)

	return v, nil
}

// GenerateDownloadToken 生成下载Token
func (s *ToolService) GenerateDownloadToken(toolID, versionID uint, ip string) (string, error) {
	return utils.GenerateDownloadToken(toolID, versionID, ip)
}

// DownloadFile 处理文件下载
func (s *ToolService) DownloadFile(versionID uint) (*model.Version, error) {
	v, err := s.versionRepo.GetByID(versionID)
	if err != nil {
		return nil, err
	}
	if v.Status != 1 {
		return nil, errors.New("该版本已下架")
	}

	// 增加下载计数
	s.toolRepo.IncrementDownload(v.ToolID)
	s.versionRepo.IncrementDownload(v.ID)

	// 记录流量统计
	s.recordTraffic(v.FileSize)

	return v, nil
}

// recordTraffic 记录流量统计到Redis
func (s *ToolService) recordTraffic(fileSize int64) {
	now := time.Now()
	ts := now.Unix()
	ctx := context.Background()

	// 下载流量
	config.RDB.IncrBy(ctx, fmt.Sprintf("traffic:download:%d", ts), fileSize)
	// 总吞吐量
	config.RDB.IncrBy(ctx, fmt.Sprintf("traffic:total:%d", ts), fileSize)
	// 下载次数
	config.RDB.Incr(ctx, fmt.Sprintf("traffic:download_count:%d", ts))
}

// GetDownloadTop 下载排行
func (s *ToolService) GetDownloadTop(limit int) ([]model.Tool, error) {
	return s.toolRepo.GetDownloadTop(limit)
}

// Search 搜索工具
func (s *ToolService) Search(keyword string, page, size int) ([]model.Tool, int64, error) {
	return s.toolRepo.ListPublished(page, size, 0, keyword)
}

// GetRecentTools 最近上传的工具
func (s *ToolService) GetRecentTools(limit int) ([]model.Tool, error) {
	var tools []model.Tool
	config.DB.Where("status = 1").Order("created_at DESC").Limit(limit).Find(&tools)
	return tools, nil
}

// GetStorageSize 统计存储空间
func (s *ToolService) GetStorageSize() int64 {
	var total int64
	filepath.Walk(config.Cfg.Storage.Path, func(path string, info os.FileInfo, err error) error {
		if !info.IsDir() && !strings.Contains(path, ".chunks") {
			total += info.Size()
		}
		return nil
	})
	return total
}

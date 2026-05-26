package api

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"easyload/model"
	"easyload/service"
	"easyload/utils"

	"github.com/gin-gonic/gin"
)

type ToolAPI struct {
	svc *service.ToolService
	log *service.LogService
}

func NewToolAPI() *ToolAPI {
	return &ToolAPI{
		svc: service.NewToolService(),
		log: service.NewLogService(),
	}
}

// ===== 前台API =====

// PublicList 前台工具列表
func (a *ToolAPI) PublicList(c *gin.Context) {
	page := utils.GetPage(c)
	size := utils.GetSize(c)
	categoryID, _ := strconv.ParseUint(c.DefaultQuery("category_id", "0"), 10, 32)
	keyword := c.DefaultQuery("keyword", "")

	tools, total, err := a.svc.ListPublished(page, size, uint(categoryID), keyword)
	if err != nil {
		utils.Fail(c, 500, "查询失败")
		return
	}
	utils.SuccessPage(c, tools, total, page, size)
}

// PublicDetail 前台工具详情
func (a *ToolAPI) PublicDetail(c *gin.Context) {
	id := utils.ParseID(c.Param("id"))
	tool, err := a.svc.GetByID(id)
	if err != nil {
		utils.Fail(c, 404, "工具不存在")
		return
	}
	utils.Success(c, tool)
}

// Search 搜索工具
func (a *ToolAPI) Search(c *gin.Context) {
	keyword := c.DefaultQuery("keyword", "")
	page := utils.GetPage(c)
	size := utils.GetSize(c)

	tools, total, err := a.svc.Search(keyword, page, size)
	if err != nil {
		utils.Fail(c, 500, "搜索失败")
		return
	}
	utils.SuccessPage(c, tools, total, page, size)
}

// GetDownloadToken 获取下载Token
func (a *ToolAPI) GetDownloadToken(c *gin.Context) {
	versionID := utils.ParseID(c.Param("version_id"))
	if versionID == 0 {
		utils.Fail(c, 400, "参数错误")
		return
	}

	// 获取版本信息
	v, err := a.svc.GetVersionByID(versionID)
	if err != nil {
		utils.Fail(c, 404, "版本不存在")
		return
	}

	ip := utils.GetClientIP(c)
	token, err := a.svc.GenerateDownloadToken(v.ToolID, versionID, ip)
	if err != nil {
		utils.Fail(c, 500, "Token生成失败")
		return
	}

	utils.Success(c, gin.H{
		"token":     token,
		"file_name": filepath.Base(v.FilePath),
		"file_size": v.FileSize,
		"md5":       v.MD5,
		"sha256":    v.SHA256,
	})
}

// Download 下载文件
func (a *ToolAPI) Download(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		utils.Fail(c, 401, "缺少下载Token")
		return
	}

	// 解析下载Token
	toolID, versionID, tokenIP, err := utils.ParseDownloadToken(token)
	if err != nil {
		utils.Fail(c, 401, "Token无效或已过期")
		return
	}

	// 校验IP
	clientIP := utils.GetClientIP(c)
	if tokenIP != "" && tokenIP != clientIP {
		a.log.LogDownload(toolID, "", versionID, "", clientIP, c.GetHeader("User-Agent"), c.GetHeader("Referer"), "blocked", 0)
		utils.Fail(c, 403, "IP校验失败")
		return
	}

	// 获取文件信息
	v, err := a.svc.DownloadFile(versionID)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}

	// 记录下载日志
	a.log.LogDownload(toolID, v.Tool.Name, versionID, v.Version, clientIP,
		c.GetHeader("User-Agent"), c.GetHeader("Referer"), "success", v.FileSize)

	filePath := v.FilePath
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		utils.Fail(c, 404, "文件不存在")
		return
	}

	// 支持Range请求（断点续传/多线程下载）
	file, err := os.Open(filePath)
	if err != nil {
		utils.Fail(c, 500, "文件读取失败")
		return
	}
	defer file.Close()

	fileInfo, _ := file.Stat()
	fileSize := fileInfo.Size()

	c.Header("Content-Disposition", "attachment; filename=\""+filepath.Base(filePath)+"\"")
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Accept-Ranges", "bytes")
	c.Header("ETag", v.MD5)

	// 处理Range请求
	rangeHeader := c.GetHeader("Range")
	if rangeHeader != "" {
		a.serveRangeFile(c, file, fileSize, rangeHeader)
		return
	}

	c.Header("Content-Length", strconv.FormatInt(fileSize, 10))
	io.Copy(c.Writer, file)
}

// serveRangeFile 处理Range请求
func (a *ToolAPI) serveRangeFile(c *gin.Context, file *os.File, fileSize int64, rangeHeader string) {
	// 解析Range: bytes=start-end
	rangeStr := strings.TrimPrefix(rangeHeader, "bytes=")
	parts := strings.Split(rangeStr, "-")
	if len(parts) != 2 {
		c.Status(http.StatusRequestedRangeNotSatisfiable)
		return
	}

	var start, end int64
	start, _ = strconv.ParseInt(parts[0], 10, 64)
	if parts[1] == "" {
		end = fileSize - 1
	} else {
		end, _ = strconv.ParseInt(parts[1], 10, 64)
	}

	if start >= fileSize || end >= fileSize || start > end {
		c.Status(http.StatusRequestedRangeNotSatisfiable)
		return
	}

	c.Header("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, fileSize))
	c.Header("Content-Length", strconv.FormatInt(end-start+1, 10))
	c.Status(http.StatusPartialContent)

	file.Seek(start, 0)
	io.CopyN(c.Writer, file, end-start+1)
}

// ===== 后台API =====

// List 后台工具列表
func (a *ToolAPI) List(c *gin.Context) {
	page := utils.GetPage(c)
	size := utils.GetSize(c)
	categoryID, _ := strconv.ParseUint(c.DefaultQuery("category_id", "0"), 10, 32)
	keyword := c.DefaultQuery("keyword", "")
	status, _ := strconv.Atoi(c.DefaultQuery("status", "-1"))

	tools, total, err := a.svc.List(page, size, uint(categoryID), keyword, status)
	if err != nil {
		utils.Fail(c, 500, "查询失败")
		return
	}
	utils.SuccessPage(c, tools, total, page, size)
}

// Create 创建工具
func (a *ToolAPI) Create(c *gin.Context) {
	var req struct {
		CategoryID  uint   `json:"category_id" binding:"required"`
		Name        string `json:"name" binding:"required"`
		Icon        string `json:"icon"`
		Description string `json:"description"`
		Tags        string `json:"tags"`
		Screenshots string `json:"screenshots"`
		VideoURL    string `json:"video_url"`
		Status      int    `json:"status"`
		Sort        int    `json:"sort"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	tool := &model.Tool{
		CategoryID:  req.CategoryID,
		Name:        req.Name,
		Icon:        req.Icon,
		Description: req.Description,
		Tags:        req.Tags,
		Screenshots: req.Screenshots,
		VideoURL:    req.VideoURL,
		Status:      req.Status,
		Sort:        req.Sort,
	}
	if tool.Status == 0 {
		tool.Status = 1
	}

	if err := a.svc.Create(tool); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}

	adminID := c.GetUint("admin_id")
	username, _ := c.Get("username")
	a.log.LogOperation(adminID, username.(string), "CREATE_TOOL", "tool", req.Name, "", utils.GetClientIP(c))

	utils.Success(c, tool)
}

// Update 更新工具
func (a *ToolAPI) Update(c *gin.Context) {
	id := utils.ParseID(c.Param("id"))
	var req struct {
		CategoryID  uint   `json:"category_id"`
		Name        string `json:"name"`
		Icon        string `json:"icon"`
		Description string `json:"description"`
		Tags        string `json:"tags"`
		Screenshots string `json:"screenshots"`
		VideoURL    string `json:"video_url"`
		Status      int    `json:"status"`
		Sort        int    `json:"sort"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	tool, err := a.svc.GetByID(id)
	if err != nil {
		utils.Fail(c, 404, "工具不存在")
		return
	}

	tool.CategoryID = req.CategoryID
	tool.Name = req.Name
	tool.Icon = req.Icon
	tool.Description = req.Description
	tool.Tags = req.Tags
	tool.Screenshots = req.Screenshots
	tool.VideoURL = req.VideoURL
	tool.Status = req.Status
	tool.Sort = req.Sort

	if err := a.svc.Update(tool); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}

	adminID := c.GetUint("admin_id")
	username, _ := c.Get("username")
	a.log.LogOperation(adminID, username.(string), "UPDATE_TOOL", "tool", tool.Name, "", utils.GetClientIP(c))

	utils.SuccessMsg(c, "更新成功")
}

// Delete 删除工具
func (a *ToolAPI) Delete(c *gin.Context) {
	id := utils.ParseID(c.Param("id"))
	if err := a.svc.Delete(id); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}

	adminID := c.GetUint("admin_id")
	username, _ := c.Get("username")
	a.log.LogOperation(adminID, username.(string), "DELETE_TOOL", "tool", c.Param("id"), "", utils.GetClientIP(c))

	utils.SuccessMsg(c, "删除成功")
}

// UpdateStatus 上下架工具
func (a *ToolAPI) UpdateStatus(c *gin.Context) {
	id := utils.ParseID(c.Param("id"))
	var req struct {
		Status int `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	if err := a.svc.UpdateStatus(id, req.Status); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}

	adminID := c.GetUint("admin_id")
	username, _ := c.Get("username")
	op := "OFF_TOOL"
	if req.Status == 1 {
		op = "ON_TOOL"
	}
	a.log.LogOperation(adminID, username.(string), op, "tool", c.Param("id"), "", utils.GetClientIP(c))

	utils.SuccessMsg(c, "操作成功")
}

// ===== 版本管理 =====

// GetVersions 获取版本列表
func (a *ToolAPI) GetVersions(c *gin.Context) {
	toolID := utils.ParseID(c.Param("id"))
	versions, err := a.svc.GetVersions(toolID)
	if err != nil {
		utils.Fail(c, 500, "查询失败")
		return
	}
	utils.Success(c, versions)
}

// DeleteVersion 删除版本
func (a *ToolAPI) DeleteVersion(c *gin.Context) {
	id := utils.ParseID(c.Param("version_id"))
	if err := a.svc.DeleteVersion(id); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}

	adminID := c.GetUint("admin_id")
	username, _ := c.Get("username")
	a.log.LogOperation(adminID, username.(string), "DELETE_VERSION", "version", c.Param("version_id"), "", utils.GetClientIP(c))

	utils.SuccessMsg(c, "删除成功")
}

// UpdateVersionStatus 版本上下架
func (a *ToolAPI) UpdateVersionStatus(c *gin.Context) {
	id := utils.ParseID(c.Param("version_id"))
	var req struct {
		Status int `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	if err := a.svc.UpdateVersionStatus(id, req.Status); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}

	utils.SuccessMsg(c, "操作成功")
}

// ===== 分片上传 =====

// CheckFile 秒传检查
func (a *ToolAPI) CheckFile(c *gin.Context) {
	fileMD5 := c.Query("md5")
	if fileMD5 == "" {
		utils.Fail(c, 400, "缺少MD5参数")
		return
	}

	exists, version, err := a.svc.CheckFileExists(fileMD5)
	if err != nil {
		utils.Fail(c, 500, "查询失败")
		return
	}

	utils.Success(c, gin.H{
		"exists":  exists,
		"version": version,
	})
}

// GetUploadedChunks 获取已上传分片
func (a *ToolAPI) GetUploadedChunks(c *gin.Context) {
	fileMD5 := c.Query("md5")
	if fileMD5 == "" {
		utils.Fail(c, 400, "缺少MD5参数")
		return
	}

	indices, err := a.svc.GetUploadedChunks(fileMD5)
	if err != nil {
		utils.Fail(c, 500, "查询失败")
		return
	}

	utils.Success(c, gin.H{
		"uploaded_indices": indices,
	})
}

// UploadChunk 上传分片
func (a *ToolAPI) UploadChunk(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.Fail(c, 400, "文件上传失败")
		return
	}

	fileMD5 := c.PostForm("file_md5")
	chunkIndex, _ := strconv.Atoi(c.PostForm("chunk_index"))
	totalChunks, _ := strconv.Atoi(c.PostForm("total_chunks"))
	chunkMD5 := c.PostForm("chunk_md5")
	fileName := c.PostForm("file_name")
	fileSize, _ := strconv.ParseInt(c.PostForm("file_size"), 10, 64)

	if fileMD5 == "" {
		utils.Fail(c, 400, "缺少文件MD5")
		return
	}

	// 读取分片数据
	src, err := file.Open()
	if err != nil {
		utils.Fail(c, 500, "文件读取失败")
		return
	}
	defer src.Close()

	chunkData := make([]byte, file.Size)
	_, err = src.Read(chunkData)
	if err != nil {
		utils.Fail(c, 500, "文件读取失败")
		return
	}

	if err := a.svc.UploadChunk(fileMD5, chunkIndex, totalChunks, chunkMD5, chunkData, fileName, fileSize); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}

	utils.SuccessMsg(c, "分片上传成功")
}

// MergeChunks 合并分片
func (a *ToolAPI) MergeChunks(c *gin.Context) {
	var req struct {
		ToolID   uint   `json:"tool_id" binding:"required"`
		Version  string `json:"version" binding:"required"`
		FileMD5  string `json:"file_md5" binding:"required"`
		FileName string `json:"file_name" binding:"required"`
		FileSize int64  `json:"file_size" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	v, err := a.svc.MergeChunks(req.ToolID, req.Version, req.FileMD5, req.FileName, req.FileSize)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}

	adminID := c.GetUint("admin_id")
	username, _ := c.Get("username")
	a.log.LogOperation(adminID, username.(string), "UPLOAD_VERSION", "version", req.Version, "", utils.GetClientIP(c))

	utils.Success(c, v)
}

package api

import (
	"easyload/config"
	"easyload/repository"
	"easyload/service"
	"easyload/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

type AdminAPI struct {
	svc *service.AdminService
	log *service.LogService
}

func NewAdminAPI() *AdminAPI {
	return &AdminAPI{
		svc: service.NewAdminService(),
		log: service.NewLogService(),
	}
}

// Login 管理员登录
func (a *AdminAPI) Login(c *gin.Context) {
	var req struct {
		Username    string `json:"username" binding:"required"`
		Password    string `json:"password" binding:"required"`
		CaptchaKey  string `json:"captcha_key" binding:"required"`
		CaptchaCode string `json:"captcha_code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	// 验证码校验
	ctx := c.Request.Context()
	storedCode, err := config.RDB.Get(ctx, "captcha:"+req.CaptchaKey).Result()
	if err != nil {
		utils.Fail(c, 400, "验证码已过期，请刷新")
		return
	}
	// 验证后立即删除
	config.RDB.Del(ctx, "captcha:"+req.CaptchaKey)
	if strings.ToLower(storedCode) != strings.ToLower(req.CaptchaCode) {
		utils.Fail(c, 400, "验证码错误")
		return
	}

	admin, token, err := a.svc.Login(req.Username, req.Password)
	ip := utils.GetClientIP(c)

	if err != nil {
		a.log.LogLogin(0, req.Username, ip, c.GetHeader("User-Agent"), false, err.Error())
		utils.Fail(c, 401, err.Error())
		return
	}

	a.log.LogLogin(admin.ID, admin.Username, ip, c.GetHeader("User-Agent"), true, "")
	utils.Success(c, gin.H{
		"token":    token,
		"admin_id": admin.ID,
		"username": admin.Username,
		"nickname": admin.Nickname,
	})
}

// GetInfo 获取当前管理员信息
func (a *AdminAPI) GetInfo(c *gin.Context) {
	adminID := c.GetUint("admin_id")
	admin, err := repository.NewAdminRepo().GetByID(adminID)
	if err != nil {
		utils.Fail(c, 404, "管理员不存在")
		return
	}
	utils.Success(c, admin)
}

// List 管理员列表
func (a *AdminAPI) List(c *gin.Context) {
	page := utils.GetPage(c)
	size := utils.GetSize(c)

	admins, total, err := a.svc.List(page, size)
	if err != nil {
		utils.Fail(c, 500, "查询失败")
		return
	}
	utils.SuccessPage(c, admins, total, page, size)
}

// Create 创建管理员
func (a *AdminAPI) Create(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required,min=6"`
		Nickname string `json:"nickname"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	if err := a.svc.Create(req.Username, req.Password, req.Nickname); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}

	// 记录操作日志
	adminID := c.GetUint("admin_id")
	username, _ := c.Get("username")
	a.log.LogOperation(adminID, username.(string), "CREATE_ADMIN", "admin", req.Username, "", utils.GetClientIP(c))

	utils.SuccessMsg(c, "创建成功")
}

// Delete 删除管理员
func (a *AdminAPI) Delete(c *gin.Context) {
	id := utils.ParseID(c.Param("id"))
	if id == 0 {
		utils.Fail(c, 400, "参数错误")
		return
	}

	adminID := c.GetUint("admin_id")
	if adminID == id {
		utils.Fail(c, 400, "不能删除自己")
		return
	}

	if err := a.svc.Delete(id); err != nil {
		utils.Fail(c, 500, "删除失败")
		return
	}

	username, _ := c.Get("username")
	a.log.LogOperation(adminID, username.(string), "DELETE_ADMIN", "admin", c.Param("id"), "", utils.GetClientIP(c))

	utils.SuccessMsg(c, "删除成功")
}

// UpdatePassword 修改密码
func (a *AdminAPI) UpdatePassword(c *gin.Context) {
	id := utils.ParseID(c.Param("id"))
	var req struct {
		Password string `json:"password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	if err := a.svc.UpdatePassword(id, req.Password); err != nil {
		utils.Fail(c, 500, "修改失败")
		return
	}

	adminID := c.GetUint("admin_id")
	username, _ := c.Get("username")
	a.log.LogOperation(adminID, username.(string), "UPDATE_PASSWORD", "admin", c.Param("id"), "", utils.GetClientIP(c))

	utils.SuccessMsg(c, "修改成功")
}

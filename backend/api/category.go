package api

import (
	"strconv"

	"easyload/service"
	"easyload/utils"

	"github.com/gin-gonic/gin"
)

type CategoryAPI struct {
	svc *service.CategoryService
	log *service.LogService
}

func NewCategoryAPI() *CategoryAPI {
	return &CategoryAPI{
		svc: service.NewCategoryService(),
		log: service.NewLogService(),
	}
}

// GetTree 获取分类树
func (a *CategoryAPI) GetTree(c *gin.Context) {
	tree, err := a.svc.GetTree()
	if err != nil {
		utils.Fail(c, 500, "查询失败")
		return
	}
	utils.Success(c, tree)
}

// ListFlat 扁平列表
func (a *CategoryAPI) ListFlat(c *gin.Context) {
	cats, err := a.svc.ListFlat()
	if err != nil {
		utils.Fail(c, 500, "查询失败")
		return
	}
	utils.Success(c, cats)
}

// Create 创建分类
func (a *CategoryAPI) Create(c *gin.Context) {
	var req struct {
		ParentID uint   `json:"parent_id"`
		Name     string `json:"name" binding:"required"`
		Icon     string `json:"icon"`
		Sort     int    `json:"sort"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	if err := a.svc.Create(req.ParentID, req.Name, req.Icon, req.Sort); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}

	adminID := c.GetUint("admin_id")
	username, _ := c.Get("username")
	a.log.LogOperation(adminID, username.(string), "CREATE_CATEGORY", "category", req.Name, "", utils.GetClientIP(c))

	utils.SuccessMsg(c, "创建成功")
}

// Update 更新分类
func (a *CategoryAPI) Update(c *gin.Context) {
	id := utils.ParseID(c.Param("id"))
	var req struct {
		ParentID uint   `json:"parent_id"`
		Name     string `json:"name" binding:"required"`
		Icon     string `json:"icon"`
		Sort     int    `json:"sort"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	if err := a.svc.Update(id, req.ParentID, req.Name, req.Icon, req.Sort); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}

	adminID := c.GetUint("admin_id")
	username, _ := c.Get("username")
	a.log.LogOperation(adminID, username.(string), "UPDATE_CATEGORY", "category", req.Name, "", utils.GetClientIP(c))

	utils.SuccessMsg(c, "更新成功")
}

// Delete 删除分类
func (a *CategoryAPI) Delete(c *gin.Context) {
	id := utils.ParseID(c.Param("id"))
	if id == 0 {
		utils.Fail(c, 400, "参数错误")
		return
	}

	if err := a.svc.Delete(id); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}

	adminID := c.GetUint("admin_id")
	username, _ := c.Get("username")
	a.log.LogOperation(adminID, username.(string), "DELETE_CATEGORY", "category", strconv.Itoa(int(id)), "", utils.GetClientIP(c))

	utils.SuccessMsg(c, "删除成功")
}

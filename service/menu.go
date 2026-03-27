package service

import (
	"net/http"
	"strconv"
	"strings"

	"go-admin/models"

	"github.com/gin-gonic/gin"
)

func GetCurrentUserMenus(c *gin.Context) {
	claim, err := getCurrentClaim(c)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "登录信息无效",
		})
		return
	}

	roleIDs, err := models.GetRoleIDsByUserID(int(claim.Id))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 查询失败",
		})
		return
	}

	menuIDs, err := models.GetMenuIDsByRoleIDs(roleIDs)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 查询失败",
		})
		return
	}

	platform := strings.TrimSpace(c.Query("platform"))
	list, err := models.GetMenusWithAncestors(menuIDs, platform)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 查询失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "查询成功",
		"result": gin.H{
			"list": list,
		},
	})
}

func GetMenuList(c *gin.Context) {
	in := &GetMenuListRequest{QueryRequest: NewQueryRequest()}
	err := c.ShouldBindQuery(in)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "参数异常",
		})
		return
	}

	var (
		cnt  int64
		list = make([]GetMenuListReply, 0)
	)

	err = models.GetMenuList(in.Keyword, in.Platform).Count(&cnt).Offset((in.Page - 1) * in.PageSize).Limit(in.PageSize).Find(&list).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 查询失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "查询成功",
		"result": gin.H{
			"list":  list,
			"count": cnt,
		},
	})
}

func AddMenu(c *gin.Context) {
	in := new(AddMenuRequest)
	err := c.ShouldBindJSON(in)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "参数异常",
		})
		return
	}

	var cnt int64
	err = models.DB.Model(new(models.SysMenu)).Where("name = ? AND parent_id = ?", in.Name, in.ParentId).Count(&cnt).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 添加失败",
		})
		return
	}
	if cnt > 0 {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "同级菜单名称已存在",
		})
		return
	}

	err = models.DB.Create(&models.SysMenu{
		Name:          in.Name,
		ParentId:      in.ParentId,
		Path:          in.Path,
		WebIcon:       in.WebIcon,
		Sort:          in.Sort,
		Level:         in.Level,
		ComponentName: in.ComponentName,
		Platform:      models.NormalizeMenuPlatform(in.Platform),
	}).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 添加失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "添加成功",
	})
}

func GetMenuDetail(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "ID不能为空",
		})
		return
	}

	mid, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "ID格式错误",
		})
		return
	}

	menu, err := models.GetMenuById(mid)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 查询失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":   200,
		"msg":    "查询成功",
		"result": menu,
	})
}

func EditMenu(c *gin.Context) {
	in := new(EditMenuRequest)
	err := c.ShouldBindJSON(in)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "参数异常",
		})
		return
	}

	var cnt int64
	err = models.DB.Model(new(models.SysMenu)).Where("name = ? AND parent_id = ? AND id != ?", in.Name, in.ParentId, in.Id).Count(&cnt).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 编辑失败",
		})
		return
	}
	if cnt > 0 {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "同级菜单名称已存在",
		})
		return
	}

	err = models.EditMenu(in.Id, &models.SysMenu{
		Name:          in.Name,
		ParentId:      in.ParentId,
		Path:          in.Path,
		WebIcon:       in.WebIcon,
		Sort:          in.Sort,
		Level:         in.Level,
		ComponentName: in.ComponentName,
		Platform:      models.NormalizeMenuPlatform(in.Platform),
	})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 编辑失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "编辑成功",
	})
}

func DeleteMenu(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "ID不能为空",
		})
		return
	}

	mid, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "ID格式错误",
		})
		return
	}

	var cnt int64
	err = models.DB.Model(new(models.SysMenu)).Where("parent_id = ?", mid).Count(&cnt).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 删除失败",
		})
		return
	}
	if cnt > 0 {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "请先删除子菜单",
		})
		return
	}

	err = models.DB.Delete(&models.SysMenu{}, mid).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 删除失败",
		})
		return
	}
	_ = models.DeleteRoleMenusByMenuID(mid)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "删除成功",
	})
}

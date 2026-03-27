package service

import (
	"go-admin/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetRoleList(c *gin.Context) {

	in := &GetRoleListRequest{NewQueryRequest()}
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
		list = make([]GetRoleListReply, 0)
	)
	err = models.GetRoleList(in.Keyword).Count(&cnt).Offset((in.Page - 1) * in.PageSize).Limit(in.PageSize).Find(&list).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 查询失败",
		})
		return
	}
	for i := range list {
		list[i].MenuIds, _ = models.GetRoleMenuIDs(list[i].Id)
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "查询成功",
		"result": gin.H{
			"list":  list,
			"count": cnt,
			"total": cnt,
		},
	})

}

// 新增
func AddRole(c *gin.Context) {
	in := new(AddRoleRequest)
	err := c.ShouldBindJSON(in)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "参数异常",
		})
		return
	}
	// 判断角色名称是否相同
	var cnt int64
	err = models.DB.Model(new(models.SysRole)).Where("name = ?", in.Name).Count(&cnt).Error
	if cnt > 0 {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "角色名称已存在",
		})
		return
	}
	// 保存数据
	role := &models.SysRole{
		Name:    in.Name,
		IsAdmin: in.IsAdmin,
		Sort:    in.Sort,
		Remark:  in.Remark,
	}
	err = models.DB.Create(role).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 添加失败",
		})
		return
	}
	if err = models.ReplaceRoleMenus(int(role.ID), in.MenuIds); err != nil {
		_ = models.DB.Delete(&models.SysRole{}, role.ID).Error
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

func GetRoleDetail(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "ID不能为空",
		})
		return
	}

	rid, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "ID格式错误",
		})
		return
	}

	role, err := models.GetRoleById(rid)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 查询失败",
		})
		return
	}
	menuIDs, err := models.GetRoleMenuIDs(rid)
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
			"id":         role.ID,
			"name":       role.Name,
			"is_admin":   role.IsAdmin,
			"sort":       role.Sort,
			"remark":     role.Remark,
			"menu_ids":   menuIDs,
			"created_at": role.CreatedAt,
			"updated_at": role.UpdatedAt,
		},
	})
}

func EditRole(c *gin.Context) {
	in := new(EditRoleRequest)
	err := c.ShouldBindJSON(in)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "参数异常",
		})
		return
	}

	var cnt int64
	err = models.DB.Model(new(models.SysRole)).Where("name = ? AND id != ?", in.Name, in.Id).Count(&cnt).Error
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
			"msg":  "角色名称已存在",
		})
		return
	}

	err = models.EditRole(in.Id, &models.SysRole{
		Name:    in.Name,
		IsAdmin: in.IsAdmin,
		Sort:    in.Sort,
		Remark:  in.Remark,
	})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 编辑失败",
		})
		return
	}
	if in.MenuIds != nil {
		if err = models.ReplaceRoleMenus(in.Id, in.MenuIds); err != nil {
			c.JSON(http.StatusOK, gin.H{
				"code": -1,
				"msg":  "系统异常, 编辑失败",
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "编辑成功",
	})
}

func DeleteRole(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "ID不能为空",
		})
		return
	}

	rid, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "ID格式错误",
		})
		return
	}

	err = models.DB.Delete(&models.SysRole{}, rid).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 删除失败",
		})
		return
	}
	_ = models.DeleteRoleMenus(rid)
	_ = models.DeleteRoleUsers(rid)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "删除成功",
	})
}

package router

import (
	"go-admin/service"

	"github.com/gin-gonic/gin"
)

func registerRoleRoutes(admin *gin.RouterGroup) {
	// 角色管理
	roleGroup := newProtectedGroup(admin, "/role", "/system/role")
	// 获取角色列表
	roleGroup.GET("/list", service.GetRoleList)
	// 添加角色
	roleGroup.POST("/add", service.AddRole)
	// 获取角色详情
	roleGroup.GET("/detail/:id", service.GetRoleDetail)
	// 编辑角色
	roleGroup.PUT("/edit", service.EditRole)
	// 删除角色
	roleGroup.DELETE("/delete/:id", service.DeleteRole)
}

package router

import (
	"go-admin/service"

	"github.com/gin-gonic/gin"
)

func registerMenuRoutes(admin *gin.RouterGroup) {
	// 菜单管理
	menuGroup := newProtectedGroup(admin, "/menu", "/system/menu")
	// 获取菜单列表
	menuGroup.GET("/list", service.GetMenuList)
	// 添加菜单
	menuGroup.POST("/add", service.AddMenu)
	// 获取菜单详情
	menuGroup.GET("/detail/:id", service.GetMenuDetail)
	// 编辑菜单
	menuGroup.PUT("/edit", service.EditMenu)
	// 删除菜单
	menuGroup.DELETE("/delete/:id", service.DeleteMenu)
	// 获取当前用户菜单
	admin.GET("/menu/current", service.GetCurrentUserMenus)
}

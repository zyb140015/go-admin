package router

import (
	"go-admin/service"

	"github.com/gin-gonic/gin"
)

func registerLogRoutes(admin *gin.RouterGroup) {
	// 日志管理
	logGroup := newProtectedGroup(admin, "/log", "/system/log")
	// 获取日志列表
	logGroup.GET("/list", service.GetLogList)
	// 获取日志详情
	logGroup.GET("/detail/:id", service.GetLogDetail)
	// 删除日志
	logGroup.DELETE("/delete/:id", service.DeleteLog)
	// 清空日志
	logGroup.DELETE("/clear", service.ClearLog)
}

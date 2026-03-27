package router

import (
	"go-admin/service"

	"github.com/gin-gonic/gin"
)

func registerUserRoutes(admin *gin.RouterGroup) {
	// 用户管理
	userManageGroup := newProtectedGroup(admin, "/user", "/system/user")
	// 获取管理员列表
	userManageGroup.GET("/list", service.GetUserList)
	// 添加管理员
	userManageGroup.POST("/add", service.AddUser)
	// 获取管理员详情
	userManageGroup.GET("/detail/:id", service.GetUserDetail)
	// 编辑管理员
	userManageGroup.PUT("/edit", service.EditUser)
	// 删除管理员
	userManageGroup.DELETE("/delete/:id", service.DeleteUser)

	// 当前用户资料
	profileGroup := newProtectedGroup(admin, "/user/profile", "/system/profile")
	// 获取当前用户资料
	profileGroup.GET("", service.GetCurrentUserProfile)
	// 更新当前用户资料
	profileGroup.PUT("", service.UpdateCurrentUserProfile)
	// 上传当前用户头像
	profileGroup.POST("/avatar", service.UploadCurrentUserAvatar)
	// 发送修改邮箱验证码
	profileGroup.POST("/email-code", service.SendProfileEmailCode)
	// 更新当前用户邮箱
	profileGroup.PUT("/email", service.UpdateCurrentUserEmail)
	// 修改当前用户密码
	profileGroup.PUT("/password", service.UpdateCurrentUserPassword)
}

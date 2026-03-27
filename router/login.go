package router

import (
	"go-admin/service"

	"github.com/gin-gonic/gin"
)

func registerLoginRoutes(r *gin.Engine) {
	// 登录
	loginGroup := r.Group("/login")
	loginGroup.POST("/password", service.Login)
	// 刷新 token
	loginGroup.POST("/refresh", service.RefreshToken)
}

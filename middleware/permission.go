package middleware

import (
	"net/http"

	"go-admin/helper"
	"go-admin/models"

	"github.com/gin-gonic/gin"
)

func RequireMenuPaths(menuPaths ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claim, ok := helper.GetUserClaim(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusOK, gin.H{"code": -1, "msg": "登录信息无效"})
			return
		}

		allowed, err := models.UserHasMenuAccess(int(claim.Id), menuPaths)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusOK, gin.H{"code": -1, "msg": "系统异常, 鉴权失败"})
			return
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusOK, gin.H{"code": -1, "msg": "无权限访问"})
			return
		}

		c.Next()
	}
}

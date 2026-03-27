package middleware

import (
	"net/http"

	"go-admin/define"
	"go-admin/helper"

	"github.com/gin-gonic/gin"
)

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		token := helper.ExtractBearerToken(auth)
		if token == "" {
			c.AbortWithStatusJSON(http.StatusOK, gin.H{"code": -1, "msg": "未登录或登录已失效"})
			return
		}
		claim, err := helper.ParseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusOK, gin.H{"code": -1, "msg": "登录信息无效"})
			return
		}
		if claim.Type == define.RefreshTokenType {
			c.AbortWithStatusJSON(http.StatusOK, gin.H{"code": -1, "msg": "请使用访问令牌访问当前接口"})
			return
		}
		c.Set(helper.UserClaimContextKey, claim)
		c.Next()
	}
}

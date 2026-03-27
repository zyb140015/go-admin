package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Cors() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		method := ctx.Request.Method
		origin := ctx.Request.Header.Get("Origin")

		// 设置动态跨域和规范的跨域头
		if origin != "" {
			ctx.Header("Access-Control-Allow-Origin", origin)
			// 允许的方法
			ctx.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, UPDATE")
			// 允许客户端包含的自定义头信息（加入了常用的鉴权请求头：Authorization、Token）
			ctx.Header("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept, AccessToken, userToken, Authorization, Token")
			// 允许前端获取的响应头响应头
			ctx.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Content-Type, New-Token, New-Expires-At")
			// 允许发送 Cookie等身份凭证
			ctx.Header("Access-Control-Allow-Credentials", "true")
			// 控制预检请求 OPTIONS 的缓存时间为 24 小时
			ctx.Header("Access-Control-Max-Age", "86400")
		}

		// 放行所有的 OPTIONS 方法预检请求
		if method == "OPTIONS" {
			ctx.AbortWithStatus(http.StatusNoContent)
			return
		}

		ctx.Next()
	}
}
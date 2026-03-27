package router

import (
	"go-admin/middleware"

	"github.com/gin-gonic/gin"
)

func App() *gin.Engine {
	r := gin.Default()
	// 跨域
	r.Use(middleware.Cors())
	r.Use(middleware.RequestLogger())
	r.Static("/uploads", "./uploads")

	registerPublicRoutes(r)
	registerAdminRoutes(r)

	return r
}

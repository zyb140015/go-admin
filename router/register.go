package router

import (
	"go-admin/middleware"

	"github.com/gin-gonic/gin"
)

type routeRegistrar func(*gin.RouterGroup)

func registerPublicRoutes(r *gin.Engine) {
	registerLoginRoutes(r)
}

func registerAdminRoutes(r *gin.Engine) {
	admin := r.Group("/")
	admin.Use(middleware.Auth())

	registrars := []routeRegistrar{
		registerUserRoutes,
		registerRoleRoutes,
		registerMenuRoutes,
		registerLogRoutes,
	}

	for _, register := range registrars {
		register(admin)
	}
}

func newProtectedGroup(admin *gin.RouterGroup, relativePath string, menuPath string) *gin.RouterGroup {
	group := admin.Group(relativePath)
	if menuPath != "" {
		group.Use(middleware.RequireMenuPaths(menuPath))
	}
	return group
}

package main

import (
	"go-admin/models"
	"go-admin/router"
	"os"
)

func main() {
	models.NewGormDB()
	r := router.App()
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8081"
	}
	r.Run(":" + port)
}

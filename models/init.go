package models

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"os"
)

var DB *gorm.DB

func NewGormDB() {
	den := os.Getenv("MYSQL_DSN")
	if den == "" {
		dbUser := getenv("MYSQL_USER", "root")
		dbPass := getenv("MYSQL_PASSWORD", "zyb123321")
		dbHost := getenv("MYSQL_HOST", "127.0.0.1")
		dbPort := getenv("MYSQL_PORT", "3306")
		dbName := getenv("MYSQL_DATABASE", "go-admin")
		den = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", dbUser, dbPass, dbHost, dbPort, dbName)
	}
	db, err := gorm.Open(mysql.Open(den), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		panic("failed to connect database")
	}
	// 自动建表
	err = db.AutoMigrate(&SysUser{}, &SysRole{}, &SysMenu{}, &SysUserRole{}, &SysRoleMenu{}, &SysLog{})
	if err != nil {
		panic("failed to migrate database")
	}
	DB = db
	if err = BackfillMenuPlatforms(); err != nil {
		panic("failed to backfill menu platforms")
	}
	if _, err = EnsureDefaultMenus(); err != nil {
		panic("failed to ensure default menus")
	}
	if err = SyncAdminRoleMenus(); err != nil {
		panic("failed to sync admin role menus")
	}
	if err = SyncLegacyUserRoles(); err != nil {
		panic("failed to sync legacy user roles")
	}
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

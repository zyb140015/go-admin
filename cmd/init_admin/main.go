package main

import (
	"fmt"

	"go-admin/models"
)

func main() {
	models.NewGormDB()

	menus, err := models.EnsureDefaultMenus()
	if err != nil {
		panic(err)
	}

	fmt.Println("menus:")
	for _, menu := range menus {
		fmt.Printf("id=%d name=%s parent_id=%d path=%s level=%d\n", menu.ID, menu.Name, menu.ParentId, menu.Path, menu.Level)
	}

	var role models.SysRole
	if err := models.DB.Where("name = ?", "管理员").First(&role).Error; err != nil {
		role = models.SysRole{Name: "管理员", IsAdmin: 1, Sort: 1, Remark: "默认管理员角色"}
		if err = models.DB.Create(&role).Error; err != nil {
			panic(err)
		}
		fmt.Printf("created role id=%d\n", role.ID)
	} else {
		fmt.Printf("role exists id=%d\n", role.ID)
	}

	menuIDs := make([]int, 0, len(menus))
	for _, menu := range menus {
		menuIDs = append(menuIDs, int(menu.ID))
	}
	if err := models.ReplaceRoleMenus(int(role.ID), menuIDs); err != nil {
		panic(err)
	}
	fmt.Printf("assigned role menus=%v\n", menuIDs)

	var admin models.SysUser
	if err := models.DB.Where("username = ?", "admin").First(&admin).Error; err != nil {
		hashedPassword, hashErr := models.HashPassword("123456")
		if hashErr != nil {
			panic(hashErr)
		}
		admin = models.SysUser{
			Username: "admin",
			Password: hashedPassword,
			Phone:    "13800000000",
			Email:    "admin@test.com",
			Remark:   "默认管理员",
		}
		if err = models.DB.Create(&admin).Error; err != nil {
			panic(err)
		}
		fmt.Printf("created admin id=%d\n", admin.ID)
	} else {
		fmt.Printf("admin exists id=%d\n", admin.ID)
		if !models.IsPasswordHashed(admin.Password) {
			hashedPassword, hashErr := models.HashPassword("123456")
			if hashErr != nil {
				panic(hashErr)
			}
			if err = models.EditUser(int(admin.ID), &models.SysUser{Password: hashedPassword}); err != nil {
				panic(err)
			}
		}
	}

	if err := models.ReplaceUserRoles(int(admin.ID), []int{int(role.ID)}); err != nil {
		panic(err)
	}
	fmt.Printf("assigned admin role=%d\n", role.ID)
}

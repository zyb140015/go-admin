package models

import (
	"sort"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SysRole struct {
	gorm.Model
	Name    string `gorm:"column:name;type:varchar(50)" json:"name"`
	IsAdmin int    `gorm:"column:is_admin;type:tinyint(1);default:0;not null" json:"is_admin"`
	Sort    int    `gorm:"column:sort;type:int;default:0;not null" json:"sort"`
	Remark  string `gorm:"column:remark;type:varchar(255)" json:"remark"`
}

type SysRoleMenu struct {
	ID     uint `gorm:"primaryKey"`
	RoleID int  `gorm:"column:role_id;type:int;not null;index:idx_role_menu,unique" json:"role_id"`
	MenuID int  `gorm:"column:menu_id;type:int;not null;index:idx_role_menu,unique" json:"menu_id"`
}

// 设置表名称
func (SysRole) TableName() string {
	return "sys_role"
}

func (SysRoleMenu) TableName() string {
	return "sys_role_menu"
}

func GetRoleList(keyword string) *gorm.DB {
	tx := DB.Model(new(SysRole)).Select("id,name,is_admin,sort,remark,created_at,updated_at")
	if keyword != "" {
		tx = tx.Where("name LIKE ?", "%"+keyword+"%")
	}
	return tx.Order("sort asc")
}

func GetRoleById(id int) (*SysRole, error) {
	data := new(SysRole)
	err := DB.Where("id = ?", id).First(data).Error
	return data, err
}

func EditRole(id int, role *SysRole) error {
	return DB.Where("id = ?", id).Updates(role).Error
}

func NormalizeMenuIDs(menuIDs []int) []int {
	if len(menuIDs) == 0 {
		return []int{}
	}

	unique := make(map[int]struct{}, len(menuIDs))
	for _, id := range menuIDs {
		if id <= 0 {
			continue
		}
		unique[id] = struct{}{}
	}

	result := make([]int, 0, len(unique))
	for id := range unique {
		result = append(result, id)
	}
	sort.Ints(result)
	return result
}

func GetRoleMenuIDs(roleID int) ([]int, error) {
	list := make([]SysRoleMenu, 0)
	err := DB.Where("role_id = ?", roleID).Order("id asc").Find(&list).Error
	if err != nil {
		return nil, err
	}

	menuIDs := make([]int, 0, len(list))
	for _, item := range list {
		menuIDs = append(menuIDs, item.MenuID)
	}
	return NormalizeMenuIDs(menuIDs), nil
}

func ReplaceRoleMenus(roleID int, menuIDs []int) error {
	menuIDs = NormalizeMenuIDs(menuIDs)
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleID).Delete(&SysRoleMenu{}).Error; err != nil {
			return err
		}
		if len(menuIDs) == 0 {
			return nil
		}

		list := make([]SysRoleMenu, 0, len(menuIDs))
		for _, menuID := range menuIDs {
			list = append(list, SysRoleMenu{RoleID: roleID, MenuID: menuID})
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&list).Error
	})
}

func DeleteRoleMenus(roleID int) error {
	return DB.Where("role_id = ?", roleID).Delete(&SysRoleMenu{}).Error
}

func DeleteRoleMenusByMenuID(menuID int) error {
	return DB.Where("menu_id = ?", menuID).Delete(&SysRoleMenu{}).Error
}

func SyncAdminRoleMenus() error {
	roles := make([]SysRole, 0)
	if err := DB.Where("is_admin = ?", 1).Find(&roles).Error; err != nil {
		return err
	}
	menus := make([]SysMenu, 0)
	if err := DB.Select("id").Find(&menus).Error; err != nil {
		return err
	}
	menuIDs := make([]int, 0, len(menus))
	for _, menu := range menus {
		menuIDs = append(menuIDs, int(menu.ID))
	}
	for _, role := range roles {
		if err := ReplaceRoleMenus(int(role.ID), menuIDs); err != nil {
			return err
		}
	}
	return nil
}

func GetMenuIDsByRoleIDs(roleIDs []int) ([]int, error) {
	roleIDs = NormalizeMenuIDs(roleIDs)
	if len(roleIDs) == 0 {
		return []int{}, nil
	}

	list := make([]SysRoleMenu, 0)
	err := DB.Where("role_id IN ?", roleIDs).Order("id asc").Find(&list).Error
	if err != nil {
		return nil, err
	}

	menuIDs := make([]int, 0, len(list))
	for _, item := range list {
		menuIDs = append(menuIDs, item.MenuID)
	}
	return NormalizeMenuIDs(menuIDs), nil
}

func GetRolesByIDs(roleIDs []int) ([]SysRole, error) {
	roles := make([]SysRole, 0)
	roleIDs = NormalizeRoleIDs(roleIDs)
	if len(roleIDs) == 0 {
		return roles, nil
	}

	err := DB.Where("id IN ?", roleIDs).Order("sort asc,id asc").Find(&roles).Error
	return roles, err
}

func IsAdminUser(userID int) (bool, error) {
	roleIDs, err := GetRoleIDsByUserID(userID)
	if err != nil {
		return false, err
	}
	if len(roleIDs) == 0 {
		return false, nil
	}

	roles, err := GetRolesByIDs(roleIDs)
	if err != nil {
		return false, err
	}
	for _, role := range roles {
		if role.IsAdmin == 1 {
			return true, nil
		}
	}

	return false, nil
}

func UserHasMenuAccess(userID int, menuPaths []string) (bool, error) {
	cleanPaths := make([]string, 0, len(menuPaths))
	for _, path := range menuPaths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		cleanPaths = append(cleanPaths, path)
	}
	if len(cleanPaths) == 0 {
		return true, nil
	}

	roleIDs, err := GetRoleIDsByUserID(userID)
	if err != nil {
		return false, err
	}
	if len(roleIDs) == 0 {
		return false, nil
	}

	roles, err := GetRolesByIDs(roleIDs)
	if err != nil {
		return false, err
	}
	for _, role := range roles {
		if role.IsAdmin == 1 {
			return true, nil
		}
	}

	menuIDs, err := GetMenuIDsByRoleIDs(roleIDs)
	if err != nil {
		return false, err
	}
	menus, err := GetMenusByIDs(menuIDs, "")
	if err != nil {
		return false, err
	}

	pathSet := make(map[string]struct{}, len(menus))
	for _, menu := range menus {
		path := strings.TrimSpace(menu.Path)
		if path == "" {
			continue
		}
		pathSet[path] = struct{}{}
	}

	for _, path := range cleanPaths {
		if _, ok := pathSet[path]; ok {
			return true, nil
		}
	}

	return false, nil
}

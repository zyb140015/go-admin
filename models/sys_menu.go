package models

import (
	"strings"

	"gorm.io/gorm"
)

const (
	MenuPlatformPC      = "pc"
	MenuPlatformDesktop = "desktop"
)

type SysMenu struct {
	gorm.Model
	Name          string `gorm:"column:name;type:varchar(50)" json:"name"`
	ParentId      int    `gorm:"column:parent_id;type:int;default:0;not null" json:"parent_id"`
	Path          string `gorm:"column:path;type:varchar(255)" json:"path"`
	WebIcon       string `gorm:"column:web_icon;type:varchar(255)" json:"web_icon"`
	Sort          int    `gorm:"column:sort;type:int;default:0;not null" json:"sort"`
	Level         int    `gorm:"column:level;type:int;default:0;not null" json:"level"`
	ComponentName string `gorm:"column:component_name;type:varchar(255)" json:"component_name"`
	Platform      string `gorm:"column:platform;type:varchar(20);default:pc;not null" json:"platform"`
}

func (SysMenu) TableName() string {
	return "sys_menu"
}

func NormalizeMenuPlatform(platform string) string {
	switch platform {
	case MenuPlatformDesktop:
		return MenuPlatformDesktop
	case MenuPlatformPC:
		fallthrough
	default:
		return MenuPlatformPC
	}
}

func GetMenuList(keyword string, platform string) *gorm.DB {
	tx := DB.Model(new(SysMenu)).Select("id,name,parent_id,path,web_icon,sort,level,component_name,platform,created_at,updated_at")
	if keyword != "" {
		tx = tx.Where("name LIKE ?", "%"+keyword+"%")
	}
	if platform != "" {
		tx = tx.Where("platform = ?", NormalizeMenuPlatform(platform))
	}
	return tx.Order("sort asc,id asc")
}

func GetMenuById(id int) (*SysMenu, error) {
	data := new(SysMenu)
	err := DB.Where("id = ?", id).First(data).Error
	return data, err
}

func EditMenu(id int, menu *SysMenu) error {
	return DB.Where("id = ?", id).Updates(menu).Error
}

func GetMenusByIDs(ids []int, platform string) ([]SysMenu, error) {
	list := make([]SysMenu, 0)
	if len(ids) == 0 {
		return list, nil
	}
	tx := DB.Where("id IN ?", ids)
	if platform != "" {
		tx = tx.Where("platform = ?", NormalizeMenuPlatform(platform))
	}
	err := tx.Order("sort asc,id asc").Find(&list).Error
	return list, err
}

func GetMenusWithAncestors(ids []int, platform string) ([]SysMenu, error) {
	if len(ids) == 0 {
		return []SysMenu{}, nil
	}
	allMenus := make([]SysMenu, 0)
	tx := DB.Order("sort asc,id asc")
	if platform != "" {
		tx = tx.Where("platform = ?", NormalizeMenuPlatform(platform))
	}
	if err := tx.Find(&allMenus).Error; err != nil {
		return nil, err
	}
	menuMap := make(map[int]SysMenu, len(allMenus))
	for _, item := range allMenus {
		menuMap[int(item.ID)] = item
	}
	need := make(map[int]struct{})
	for _, id := range ids {
		for current := id; current > 0; {
			menu, ok := menuMap[current]
			if !ok {
				break
			}
			need[current] = struct{}{}
			current = menu.ParentId
		}
	}
	list := make([]SysMenu, 0, len(need))
	for _, item := range allMenus {
		if _, ok := need[int(item.ID)]; ok {
			list = append(list, item)
		}
	}
	return list, nil
}

// BackfillMenuPlatforms normalizes historical menu platform values.
func BackfillMenuPlatforms() error {
	menus := make([]SysMenu, 0)
	if err := DB.Find(&menus).Error; err != nil {
		return err
	}

	defaultPlatformByPath := make(map[string]string, len(DefaultMenuConfigs))
	for _, item := range DefaultMenuConfigs {
		defaultPlatformByPath[item.Path] = NormalizeMenuPlatform(item.Platform)
	}

	for _, menu := range menus {
		targetPlatform, ok := defaultPlatformByPath[menu.Path]
		if !ok {
			targetPlatform = inferMenuPlatform(menu.Path, menu.Platform)
		}

		if menu.Platform == targetPlatform {
			continue
		}

		if err := DB.Model(&SysMenu{}).Where("id = ?", menu.ID).Update("platform", targetPlatform).Error; err != nil {
			return err
		}
	}

	return nil
}

func inferMenuPlatform(path string, currentPlatform string) string {
	normalizedCurrentPlatform := NormalizeMenuPlatform(currentPlatform)
	trimmedPath := strings.TrimSpace(path)
	if trimmedPath == "" {
		return normalizedCurrentPlatform
	}

	desktopPrefixes := []string{
		"/bi",
		"/tenant",
		"/orgs",
		"/users",
		"/roles",
		"/menus",
		"/dict",
		"/announcements",
		"/logs",
		"/monitor",
		"/messages",
		"/sysconfig",
	}

	if trimmedPath == "/" || trimmedPath == "/profile" {
		return MenuPlatformDesktop
	}

	for _, prefix := range desktopPrefixes {
		if strings.HasPrefix(trimmedPath, prefix) {
			return MenuPlatformDesktop
		}
	}

	if strings.HasPrefix(trimmedPath, "/system") {
		return MenuPlatformPC
	}

	return normalizedCurrentPlatform
}

func EnsureDefaultMenus() ([]SysMenu, error) {
	createdMap := make(map[string]SysMenu)
	for _, item := range DefaultMenuConfigs {
		parentID := 0
		if item.ParentKey != "" {
			parent, ok := createdMap[item.ParentKey]
			if !ok {
				return nil, gorm.ErrRecordNotFound
			}
			parentID = int(parent.ID)
		}

		menu := SysMenu{}
		err := DB.Where("path = ?", item.Path).First(&menu).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return nil, err
		}
		menu.Name = item.Name
		menu.ParentId = parentID
		menu.Path = item.Path
		menu.WebIcon = item.WebIcon
		menu.Sort = item.Sort
		menu.Level = item.Level
		menu.ComponentName = item.ComponentName
		menu.Platform = NormalizeMenuPlatform(item.Platform)
		if menu.ID == 0 {
			if err := DB.Create(&menu).Error; err != nil {
				return nil, err
			}
		} else {
			if err := DB.Save(&menu).Error; err != nil {
				return nil, err
			}
		}
		createdMap[item.Key] = menu
	}

	menus := make([]SysMenu, 0)
	if err := DB.Order("sort asc,id asc").Find(&menus).Error; err != nil {
		return nil, err
	}
	return menus, nil
}

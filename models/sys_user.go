package models

import (
	"errors"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SysUser struct {
	gorm.Model
	Username  string `gorm:"column:username;type:varchar(50)" json:"username"`
	Password  string `gorm:"column:password;type:varchar(255)" json:"password"`
	Phone     string `gorm:"column:phone;type:varchar(20)" json:"phone"`
	WxUnionId string `gorm:"column:wx_union_id;type:varchar(255)" json:"wxUnionId"`
	WxOpenId  string `gorm:"column:wx_open_id;type:varchar(255)" json:"wxOpenId"`
	Avatar    string `gorm:"column:avatar;type:varchar(255)" json:"avatar"`
	Sex       string `gorm:"column:sex;type:varchar(20)" json:"sex"`
	Email     string `gorm:"column:email;type:varchar(100)" json:"email"`
	Remark    string `gorm:"column:remark;type:varchar(255)" json:"remark"`
	RoleIds   string `gorm:"column:role_ids;type:varchar(255)" json:"role_ids"`
}

type SysUserRole struct {
	ID     uint `gorm:"primaryKey"`
	UserID int  `gorm:"column:user_id;type:int;not null;index:idx_user_role,unique" json:"user_id"`
	RoleID int  `gorm:"column:role_id;type:int;not null;index:idx_user_role,unique" json:"role_id"`
}

// 设置表名称
func (SysUser) TableName() string {
	return "sys_user"
}

func (SysUserRole) TableName() string {
	return "sys_user_role"
}

// 根据用户名和密码查询数据
func GetUserByUsernamePassword(username string, password string) (*SysUser, error) {
	data := new(SysUser)
	err := DB.Where("username = ?", username).First(data).Error
	if err != nil {
		return data, err
	}
	matched, hashErr := CheckPassword(data.Password, password)
	if hashErr != nil {
		return nil, hashErr
	}
	if !matched {
		return nil, gorm.ErrRecordNotFound
	}
	if !IsPasswordHashed(data.Password) {
		if hashed, err := HashPassword(password); err == nil {
			_ = EditUser(int(data.ID), &SysUser{Password: hashed})
			data.Password = hashed
		}
	}
	return data, nil
}

func GetUserList(keyword string) *gorm.DB {
	tx := DB.Model(new(SysUser)).Select("id,username,phone,avatar,created_at,updated_at")
	if keyword != "" {
		tx = tx.Where("username LIKE ?", "%"+keyword+"%")
	}
	return tx
}

// 根据id获取管理员信息
func GetUserById(id int) (*SysUser, error) {
	data := new(SysUser)
	err := DB.Where("id = ?", id).First(data).Error
	return data, err
}

// 编辑管理员信息
func EditUser(id int, user *SysUser) error {
	return DB.Where("id = ?", id).Updates(user).Error
}

func IsPasswordHashed(password string) bool {
	return strings.HasPrefix(password, "$2a$") || strings.HasPrefix(password, "$2b$") || strings.HasPrefix(password, "$2y$")
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func CheckPassword(storedPassword string, plainPassword string) (bool, error) {
	if storedPassword == "" {
		return false, nil
	}
	if !IsPasswordHashed(storedPassword) {
		return storedPassword == plainPassword, nil
	}
	err := bcrypt.CompareHashAndPassword([]byte(storedPassword), []byte(plainPassword))
	if err == nil {
		return true, nil
	}
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return false, nil
	}
	return false, err
}

func ParseRoleIDs(roleIDs string) []int {
	if roleIDs == "" {
		return []int{}
	}

	list := make([]int, 0)
	for _, item := range strings.Split(roleIDs, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		id, err := strconv.Atoi(item)
		if err != nil {
			continue
		}
		list = append(list, id)
	}
	return list
}

func JoinRoleIDs(roleIDs []int) string {
	if len(roleIDs) == 0 {
		return ""
	}

	parts := make([]string, 0, len(roleIDs))
	for _, id := range roleIDs {
		if id <= 0 {
			continue
		}
		parts = append(parts, strconv.Itoa(id))
	}
	return strings.Join(parts, ",")
}

func NormalizeRoleIDs(roleIDs []int) []int {
	if len(roleIDs) == 0 {
		return []int{}
	}

	unique := make(map[int]struct{}, len(roleIDs))
	for _, id := range roleIDs {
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

func GetRoleNamesByIDs(roleIDs []int) ([]string, error) {
	roleIDs = NormalizeRoleIDs(roleIDs)
	if len(roleIDs) == 0 {
		return []string{}, nil
	}

	roles := make([]SysRole, 0)
	err := DB.Model(new(SysRole)).Select("id,name").Where("id IN ?", roleIDs).Order("sort asc,id asc").Find(&roles).Error
	if err != nil {
		return nil, err
	}

	roleMap := make(map[int]string, len(roles))
	for _, role := range roles {
		roleMap[int(role.ID)] = role.Name
	}

	result := make([]string, 0, len(roleIDs))
	for _, id := range roleIDs {
		if name, ok := roleMap[id]; ok {
			result = append(result, name)
		}
	}

	return result, nil
}

func GetUserRoleMap(userIDs []int) (map[int][]int, error) {
	result := make(map[int][]int)
	userIDs = NormalizeRoleIDs(userIDs)
	if len(userIDs) == 0 {
		return result, nil
	}

	list := make([]SysUserRole, 0)
	err := DB.Where("user_id IN ?", userIDs).Order("id asc").Find(&list).Error
	if err != nil {
		return nil, err
	}

	for _, item := range list {
		result[item.UserID] = append(result[item.UserID], item.RoleID)
	}

	for userID, roleIDs := range result {
		result[userID] = NormalizeRoleIDs(roleIDs)
	}

	return result, nil
}

func GetRoleIDsByUserID(userID int) ([]int, error) {
	roleMap, err := GetUserRoleMap([]int{userID})
	if err != nil {
		return nil, err
	}
	return roleMap[userID], nil
}

func ReplaceUserRoles(userID int, roleIDs []int) error {
	roleIDs = NormalizeRoleIDs(roleIDs)
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&SysUserRole{}).Error; err != nil {
			return err
		}
		if len(roleIDs) == 0 {
			return nil
		}

		list := make([]SysUserRole, 0, len(roleIDs))
		for _, roleID := range roleIDs {
			list = append(list, SysUserRole{UserID: userID, RoleID: roleID})
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&list).Error
	})
}

func DeleteUserRoles(userID int) error {
	return DB.Where("user_id = ?", userID).Delete(&SysUserRole{}).Error
}

func DeleteRoleUsers(roleID int) error {
	return DB.Where("role_id = ?", roleID).Delete(&SysUserRole{}).Error
}

func SyncLegacyUserRoles() error {
	users := make([]SysUser, 0)
	err := DB.Model(new(SysUser)).Select("id,role_ids").Where("role_ids <> ''").Find(&users).Error
	if err != nil {
		return err
	}

	for _, user := range users {
		roleIDs := NormalizeRoleIDs(ParseRoleIDs(user.RoleIds))
		if len(roleIDs) == 0 {
			continue
		}

		current := make([]SysUserRole, 0)
		err = DB.Where("user_id = ?", int(user.ID)).Find(&current).Error
		if err != nil {
			return err
		}
		if len(current) > 0 {
			continue
		}
		if err = ReplaceUserRoles(int(user.ID), roleIDs); err != nil {
			return err
		}
	}

	return nil
}

package service

import (
	"go-admin/helper"
	"go-admin/models"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type emailCodeState struct {
	Code      string
	Email     string
	ExpiredAt time.Time
}

var profileEmailCodeStore = struct {
	sync.RWMutex
	data map[int]emailCodeState
}{
	data: make(map[int]emailCodeState),
}

// 获取管理员数据
func GetUserList(c *gin.Context) {
	in := &GetUserListRequest{NewQueryRequest()}
	err := c.ShouldBindQuery(in)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "参数异常",
		})
		return
	}

	var (
		cnt  int64
		list = make([]GetUserListReply, 0)
	)

	err = models.GetUserList(in.Keyword).Count(&cnt).Offset((in.Page - 1) * in.PageSize).Limit(in.PageSize).Find(&list).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 查询失败",
		})
		return
	}

	userIDs := make([]int, 0, len(list))
	for _, item := range list {
		userIDs = append(userIDs, item.Id)
	}
	roleMap, err := models.GetUserRoleMap(userIDs)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 查询失败",
		})
		return
	}

	for i := range list {
		list[i].RoleIds = roleMap[list[i].Id]
		list[i].RoleNames, _ = models.GetRoleNamesByIDs(list[i].RoleIds)
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "查询成功",
		"result": gin.H{
			"list":  list,
			"count": cnt,
		},
	})

}

// 添加管理员
func AddUser(c *gin.Context) {
	in := new(AddUserRequest)
	err := c.ShouldBindJSON(in)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "参数异常",
		})
		return
	}

	// 判断用户名是否相同
	var cnt int64
	err = models.DB.Model(new(models.SysUser)).Where("username = ?", in.Username).Count(&cnt).Error
	if cnt > 0 {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "用户名已存在",
		})
		return
	}

	// 保存数据
	hashedPassword, err := models.HashPassword(in.Password)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "系统异常, 添加失败"})
		return
	}
	user := &models.SysUser{
		Username: in.Username,
		Password: hashedPassword,
		Phone:    in.Phone,
		Email:    in.Email,
		Remark:   in.Remark,
	}
	err = models.DB.Create(user).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 添加失败",
		})
		return
	}
	if err = models.ReplaceUserRoles(int(user.ID), in.RoleIds); err != nil {
		_ = models.DB.Delete(&models.SysUser{}, user.ID).Error
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 添加失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "添加成功",
	})
}

func GetUserDetail(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "ID不能为空",
		})
		return
	}
	uid, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "ID格式错误",
		})
		return
	}
	user, err := models.GetUserById(uid)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 查询失败",
		})
		return
	}

	roleMap, err := models.GetUserRoleMap([]int{uid})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 查询失败",
		})
		return
	}
	roleIDs := roleMap[uid]
	if len(roleIDs) == 0 {
		roleIDs = models.NormalizeRoleIDs(models.ParseRoleIDs(user.RoleIds))
	}
	roleNames, _ := models.GetRoleNamesByIDs(roleIDs)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "查询成功",
		"result": gin.H{
			"id":         user.ID,
			"username":   user.Username,
			"password":   "",
			"phone":      user.Phone,
			"email":      user.Email,
			"remark":     user.Remark,
			"avatar":     user.Avatar,
			"role_ids":   roleIDs,
			"role_names": roleNames,
		},
	})
}

func GetCurrentUserProfile(c *gin.Context) {
	user, err := getCurrentUser(c)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "登录信息无效"})
		return
	}
	isAdmin := 0
	if adminFlag, adminErr := models.IsAdminUser(int(user.ID)); adminErr == nil && adminFlag {
		isAdmin = 1
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "查询成功",
		"result": UserProfileReply{
			Id:        int(user.ID),
			Username:  user.Username,
			Email:     user.Email,
			Avatar:    user.Avatar,
			Sex:       user.Sex,
			IsAdmin:   isAdmin,
			CreatedAt: user.CreatedAt.Format("2006-01-02"),
		},
	})
}

func UpdateCurrentUserProfile(c *gin.Context) {
	user, err := getCurrentUser(c)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "登录信息无效"})
		return
	}

	in := new(UpdateProfileRequest)
	if err = c.ShouldBindJSON(in); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "参数异常"})
		return
	}

	var cnt int64
	err = models.DB.Model(new(models.SysUser)).Where("username = ? AND id != ?", in.Username, user.ID).Count(&cnt).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "系统异常, 编辑失败"})
		return
	}
	if cnt > 0 {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "用户名已存在"})
		return
	}

	err = models.EditUser(int(user.ID), &models.SysUser{
		Username: in.Username,
		Avatar:   in.Avatar,
		Sex:      in.Sex,
	})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "系统异常, 编辑失败"})
		return
	}

	updated, _ := models.GetUserById(int(user.ID))
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "保存成功",
		"result": gin.H{
			"id":         updated.ID,
			"username":   updated.Username,
			"email":      updated.Email,
			"avatar":     updated.Avatar,
			"sex":        updated.Sex,
			"created_at": updated.CreatedAt.Format("2006-01-02"),
		},
	})
}

func UploadCurrentUserAvatar(c *gin.Context) {
	user, err := getCurrentUser(c)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "登录信息无效"})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "请选择头像文件"})
		return
	}

	if err = os.MkdirAll("uploads/avatar", 0755); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "创建上传目录失败"})
		return
	}

	ext := filepath.Ext(file.Filename)
	if ext == "" {
		ext = ".png"
	}
	fileName := strconv.FormatInt(time.Now().UnixNano(), 10) + ext
	relativePath := "/uploads/avatar/" + fileName
	absPath := filepath.Join("uploads", "avatar", fileName)

	if err = c.SaveUploadedFile(file, absPath); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "上传失败"})
		return
	}

	err = models.EditUser(int(user.ID), &models.SysUser{Avatar: relativePath})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "保存头像失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":   200,
		"msg":    "上传成功",
		"result": gin.H{"avatar": relativePath},
	})
}

func SendProfileEmailCode(c *gin.Context) {
	user, err := getCurrentUser(c)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "登录信息无效"})
		return
	}

	in := new(SendEmailCodeRequest)
	if err = c.ShouldBindJSON(in); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "邮箱格式不正确"})
		return
	}

	code := strconv.FormatInt(time.Now().UnixNano()%1000000+1000000, 10)[1:7]
	profileEmailCodeStore.Lock()
	profileEmailCodeStore.data[int(user.ID)] = emailCodeState{
		Code:      code,
		Email:     in.Email,
		ExpiredAt: time.Now().Add(5 * time.Minute),
	}
	profileEmailCodeStore.Unlock()

	err = helper.SendMail([]string{in.Email}, "go-admin 邮箱验证码", "<div style='font-family:Arial,sans-serif;font-size:14px;color:#2f4f7f'>您好，<br/><br/>您的邮箱验证码为：<b style='font-size:22px;color:#409eff'>"+code+"</b><br/>验证码 5 分钟内有效，请勿泄露给他人。<br/><br/>go-admin</div>")
	if err != nil {
		profileEmailCodeStore.Lock()
		delete(profileEmailCodeStore.data, int(user.ID))
		profileEmailCodeStore.Unlock()
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "验证码发送失败，请检查 SMTP 配置"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "验证码已发送，请注意查收邮箱",
	})
}

func UpdateCurrentUserEmail(c *gin.Context) {
	user, err := getCurrentUser(c)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "登录信息无效"})
		return
	}

	in := new(UpdateProfileEmailRequest)
	if err = c.ShouldBindJSON(in); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "参数异常"})
		return
	}

	profileEmailCodeStore.RLock()
	state, ok := profileEmailCodeStore.data[int(user.ID)]
	profileEmailCodeStore.RUnlock()
	if !ok || state.Email != in.Email || state.Code != in.Code || time.Now().After(state.ExpiredAt) {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "验证码无效或已过期"})
		return
	}

	var cnt int64
	err = models.DB.Model(new(models.SysUser)).Where("email = ? AND id != ?", in.Email, user.ID).Count(&cnt).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "系统异常, 修改失败"})
		return
	}
	if cnt > 0 {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "邮箱已被占用"})
		return
	}

	err = models.EditUser(int(user.ID), &models.SysUser{Email: in.Email})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "系统异常, 修改失败"})
		return
	}

	profileEmailCodeStore.Lock()
	delete(profileEmailCodeStore.data, int(user.ID))
	profileEmailCodeStore.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"code":   200,
		"msg":    "邮箱修改成功",
		"result": gin.H{"email": in.Email},
	})
}

func UpdateCurrentUserPassword(c *gin.Context) {
	user, err := getCurrentUser(c)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "登录信息无效"})
		return
	}

	in := new(UpdateProfilePasswordRequest)
	if err = c.ShouldBindJSON(in); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "参数异常"})
		return
	}

	matched, err := models.CheckPassword(user.Password, in.OldPassword)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "系统异常, 修改失败"})
		return
	}
	if !matched {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "旧密码不正确"})
		return
	}
	if len(in.NewPassword) < 6 || len(in.NewPassword) > 18 {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "新密码长度需为6-18位"})
		return
	}
	if in.NewPassword == in.OldPassword {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "新密码不能与旧密码相同"})
		return
	}

	hashedPassword, err := models.HashPassword(in.NewPassword)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "系统异常, 修改失败"})
		return
	}
	err = models.EditUser(int(user.ID), &models.SysUser{Password: hashedPassword})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "系统异常, 修改失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "密码修改成功"})
}

func EditUser(c *gin.Context) {
	in := new(EditUserRequest)
	err := c.ShouldBindJSON(in)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "参数异常",
		})
		return
	}
	// 判断用户名是否相同
	var cnt int64
	err = models.DB.Model(new(models.SysUser)).Where("username = ? AND id != ?", in.Username, in.Id).Count(&cnt).Error
	if cnt > 0 {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "用户名已存在",
		})
		return
	}
	// 编辑数据
	updateUser := &models.SysUser{
		Username: in.Username,
		Phone:    in.Phone,
		Email:    in.Email,
		Remark:   in.Remark,
	}
	if in.Password != "" {
		hashedPassword, err := models.HashPassword(in.Password)
		if err != nil {
			c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "系统异常, 编辑失败"})
			return
		}
		updateUser.Password = hashedPassword
	}
	err = models.EditUser(in.Id, &models.SysUser{
		Username: updateUser.Username,
		Password: updateUser.Password,
		Phone:    updateUser.Phone,
		Email:    updateUser.Email,
		Remark:   updateUser.Remark,
	})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 编辑失败",
		})
		return
	}
	if err = models.ReplaceUserRoles(in.Id, in.RoleIds); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 编辑失败",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "编辑成功",
	})
}

// 删除管理员
func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "ID不能为空",
		})
		return
	}
	uid, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "ID格式错误",
		})
		return
	}
	err = models.DB.Delete(&models.SysUser{}, uid).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 删除失败",
		})
		return
	}
	_ = models.DeleteUserRoles(uid)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "删除成功",
	})
}

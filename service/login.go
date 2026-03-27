package service

import (
	"errors"
	"net/http"

	"go-admin/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Login(c *gin.Context) {
	in := new(LoginRequest)
	err := c.ShouldBindJSON(in)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "参数异常",
		})
		return
	}

	sysUser, err := models.GetUserByUsernamePassword(in.Username, in.Password)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusOK, gin.H{
				"code": -1,
				"msg":  "用户名或密码错误",
			})
			return
		}
		// 如果是查库时的其他不知名错误
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统异常, 登录失败",
		})
		return
	}

	data, err := issueTokenPair(sysUser)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  err.Error(),
		})
		return
	}
	isAdmin := 0
	if adminFlag, adminErr := models.IsAdminUser(int(sysUser.ID)); adminErr == nil && adminFlag {
		isAdmin = 1
	}
	userInfo := gin.H{
		"id":         sysUser.ID,
		"username":   sysUser.Username,
		"phone":      sysUser.Phone,
		"avatar":     sysUser.Avatar,
		"sex":        sysUser.Sex,
		"is_admin":   isAdmin,
		"email":      sysUser.Email,
		"remark":     sysUser.Remark,
		"created_at": sysUser.CreatedAt,
		"updated_at": sysUser.UpdatedAt,
	}
	c.JSON(http.StatusOK, gin.H{
		"code":     200,
		"msg":      "登陆成功",
		"result":   data,
		"userInfo": userInfo,
	})
}

func RefreshToken(c *gin.Context) {
	in := new(RefreshTokenRequest)
	if err := c.ShouldBindJSON(in); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "参数异常"})
		return
	}

	claim, err := parseRefreshToken(in.RefreshToken)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "刷新令牌无效"})
		return
	}

	user, err := models.GetUserById(int(claim.Id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "用户不存在或已被禁用"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "系统异常, 刷新失败"})
		return
	}

	data, err := issueTokenPair(user)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": -1, "msg": "系统异常, 刷新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":   200,
		"msg":    "刷新成功",
		"result": data,
	})
}

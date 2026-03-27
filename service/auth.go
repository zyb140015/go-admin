package service

import (
	"errors"

	"go-admin/define"
	"go-admin/helper"
	"go-admin/models"

	"github.com/gin-gonic/gin"
)

func issueTokenPair(user *models.SysUser) (*LoginPasswordReply, error) {
	token, err := helper.GenerateToken(user.ID, user.Username, define.TokenExpire)
	if err != nil {
		return nil, err
	}

	refreshToken, err := helper.GenerateRefreshToken(user.ID, user.Username, define.RefreshTokenExpire)
	if err != nil {
		return nil, err
	}

	return &LoginPasswordReply{
		Token:        token,
		RefreshToken: refreshToken,
	}, nil
}

func parseRefreshToken(refreshToken string) (*define.UserClaim, error) {
	claim, err := helper.ParseToken(refreshToken)
	if err != nil {
		return nil, err
	}
	if claim.Type != define.RefreshTokenType {
		return nil, errors.New("invalid refresh token type")
	}
	return claim, nil
}

func getCurrentClaim(c *gin.Context) (*define.UserClaim, error) {
	claim, ok := helper.GetUserClaim(c)
	if !ok {
		return nil, errors.New("user claim not found")
	}
	return claim, nil
}

func getCurrentUser(c *gin.Context) (*models.SysUser, error) {
	claim, err := getCurrentClaim(c)
	if err != nil {
		return nil, err
	}
	return models.GetUserById(int(claim.Id))
}

package define

import (
	"os"
	"time"

	"github.com/dgrijalva/jwt-go"
)

var (
	// jwt密钥
	Jwtkey = getEnv("JWT_SECRET", "sys-admin-change-me")
	// token有效时长
	TokenExpire = time.Second * 3600 * 24 * 7
	// refresh token有效时长
	RefreshTokenExpire = time.Second * 3600 * 24 * 14
	// 默认分页大小
	DefaultPageSize = 10
	// 默认分页
	DefaultPage = 1
)

const (
	AccessTokenType  = "access"
	RefreshTokenType = "refresh"
)

func getEnv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

type UserClaim struct {
	Id      uint
	Name    string
	IsAdmin bool
	Type    string
	jwt.StandardClaims
}

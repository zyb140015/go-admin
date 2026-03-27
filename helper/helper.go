package helper

import (
	"go-admin/define"
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
)

const UserClaimContextKey = "user_claim"

func GenerateToken(id uint, name string, expireIn time.Duration) (string, error) {
	return generateToken(id, name, define.AccessTokenType, expireIn)
}

func GenerateRefreshToken(id uint, name string, expireIn time.Duration) (string, error) {
	return generateToken(id, name, define.RefreshTokenType, expireIn)
}

func generateToken(id uint, name string, tokenType string, expireIn time.Duration) (string, error) {
	uc := define.UserClaim{
		Id:   id,
		Name: name,
		Type: tokenType,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(expireIn).Unix(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, uc)
	tokenString, err := token.SignedString([]byte(define.Jwtkey))
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func ParseToken(tokenString string) (*define.UserClaim, error) {
	token, err := jwt.ParseWithClaims(tokenString, &define.UserClaim{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(define.Jwtkey), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*define.UserClaim)
	if !ok || !token.Valid {
		return nil, jwt.ErrSignatureInvalid
	}
	return claims, nil
}

func ExtractBearerToken(auth string) string {
	return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
}

func GetUserClaim(c *gin.Context) (*define.UserClaim, bool) {
	value, exists := c.Get(UserClaimContextKey)
	if !exists {
		return nil, false
	}

	claim, ok := value.(*define.UserClaim)
	if !ok || claim == nil {
		return nil, false
	}

	return claim, true
}

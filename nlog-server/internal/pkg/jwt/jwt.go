// Package jwt 封装 Access Token 的签发与解析。
// Refresh Token 为不透明 UUID 字符串，不入 JWT，存储于 refresh_tokens 表（存 SHA-256 哈希）。
package jwt

import (
	"errors"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	UserID  int64  `json:"user_id"`
	Email   string `json:"email"`
	TokenID string `json:"token_id"` // 设备级唯一标识，用于 Redis 白名单校验与多设备管理
	jwtlib.RegisteredClaims
}

// NewTokenID 生成设备级 Token 唯一标识。
func NewTokenID() string { return uuid.NewString() }

// GenAccessToken 签发 Access Token。
func GenAccessToken(secret string, ttl time.Duration, userID int64, email, tokenID string) (string, error) {
	now := time.Now()
	claims := &Claims{
		UserID:  userID,
		Email:   email,
		TokenID: tokenID,
		RegisteredClaims: jwtlib.RegisteredClaims{
			IssuedAt:  jwtlib.NewNumericDate(now),
			ExpiresAt: jwtlib.NewNumericDate(now.Add(ttl)),
			Issuer:    "nlog",
		},
	}
	return jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// ParseAccessToken 解析并校验 Access Token。
func ParseAccessToken(secret, tokenStr string) (*Claims, error) {
	token, err := jwtlib.ParseWithClaims(tokenStr, &Claims{}, func(t *jwtlib.Token) (any, error) {
		if _, ok := t.Method.(*jwtlib.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

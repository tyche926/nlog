package middleware

import (
	"context"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/tyche926/nlog/internal/pkg/errcode"
	"github.com/tyche926/nlog/internal/pkg/jwt"
)

const tokenWhitelistPrefix = "token:"

// AuthMiddleware JWT 认证：
//  1. 解析 Bearer Token；
//  2. 校验 Redis 白名单（支持多设备登录管理与主动踢出）。
//
// Redis 不可用时 fail-open 放行（v0.1 决策：可用性优先）。
func AuthMiddleware(rdb *redis.Client, secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			respondAbort(c, errcode.ErrUnauthorized)
			return
		}
		claims, err := jwt.ParseAccessToken(secret, header[7:])
		if err != nil {
			respondAbort(c, errcode.ErrTokenInvalid)
			return
		}
		if rdb != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 300*time.Millisecond)
			n, err := rdb.Exists(ctx, tokenWhitelistPrefix+claims.TokenID).Result()
			cancel()
			if err == nil && n == 0 {
				respondAbort(c, errcode.ErrSessionExpired)
				return
			}
			// err != nil：Redis 异常，放行（fail-open）
		}
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("token_id", claims.TokenID)
		c.Next()
	}
}

func respondAbort(c *gin.Context, e *errcode.Error) {
	c.AbortWithStatusJSON(e.HTTP, gin.H{"code": e.Code, "msg": e.Msg, "request_id": c.GetString("request_id")})
}

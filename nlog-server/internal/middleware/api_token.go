package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/tyche926/nlog/internal/pkg/errcode"
	"github.com/tyche926/nlog/internal/service"
)

// reqUserIDKey MCP 工具从请求上下文读取用户 ID 的私有 key。
type reqUserIDKey struct{}

// APITokenAuth API Token 认证（/mcp 端点用）：
//  1. 从 Authorization: Bearer nlog_xxx 或 X-API-Token 头取明文 token；
//  2. 哈希查库校验有效性（含过期时间）；
//  3. 有效时刷新 last_used_at，并将 user_id 同时写入：
//     - gin 上下文（key 与 JWT 中间件一致，均为 "user_id"）；
//     - 请求上下文（供 MCP 工具处理函数读取，实现每个 token 只访问自己的数据）。
func APITokenAuth(tokenSvc *service.TokenService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("X-API-Token")
		if token == "" {
			if header := c.GetHeader("Authorization"); strings.HasPrefix(header, "Bearer ") {
				token = header[7:]
			}
		}
		if !strings.HasPrefix(token, service.APITokenPrefix) {
			respondAbort(c, errcode.ErrUnauthorized)
			return
		}
		uid, err := tokenSvc.GetValidUserIDByToken(c.Request.Context(), token)
		if err != nil {
			respondAbort(c, errcode.ErrTokenInvalid)
			return
		}
		sum := sha256.Sum256([]byte(token))
		tokenSvc.TouchLastUsed(c.Request.Context(), hex.EncodeToString(sum[:]))

		c.Set("user_id", int64(uid))
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), reqUserIDKey{}, uid))
		c.Next()
	}
}

// UserIDFromRequestContext 从请求派生的 ctx 中取当前用户 ID（MCP 工具用）。
func UserIDFromRequestContext(ctx context.Context) (uint64, bool) {
	uid, ok := ctx.Value(reqUserIDKey{}).(uint64)
	return uid, ok
}

package middleware

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// luaFixedWindow 固定窗口计数限流（Redis INCR + EXPIRE 原子化）。
var luaFixedWindow = redis.NewScript(`
local c = redis.call('INCR', KEYS[1])
if c == 1 then
  redis.call('EXPIRE', KEYS[1], ARGV[1])
end
return c
`)

// RateLimit 基于 Redis 的接口限流，limit 次/分钟，key = ratelimit:{ip}:{path}。
// Redis 不可用时 fail-open 放行（可用性优先，v0.1 决策，见开发日志）。
func RateLimit(rdb *redis.Client, limit int) gin.HandlerFunc {
	return func(c *gin.Context) {
		if rdb != nil {
			key := "ratelimit:" + c.ClientIP() + ":" + c.FullPath()
			if key == "ratelimit::" { // FullPath 为空（404 等）时退化为 IP 维度
				key = "ratelimit:" + c.ClientIP() + ":other"
			}
			ctx, cancel := context.WithTimeout(c.Request.Context(), 300*time.Millisecond)
			count, err := luaFixedWindow.Run(ctx, rdb, []string{key}, 60).Int()
			cancel()
			if err == nil && count > limit {
				c.AbortWithStatusJSON(429, gin.H{"code": 429, "msg": "请求过于频繁，请稍后重试"})
				return
			}
		}
		c.Next()
	}
}

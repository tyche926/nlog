package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Recovery 捕获 panic，返回 500，避免进程退出。
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[recovery] panic: %v, path=%s, request_id=%s", r, c.Request.URL.Path, c.GetString("request_id"))
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"code": 500, "msg": "服务器繁忙，请稍后重试", "request_id": c.GetString("request_id"),
				})
			}
		}()
		c.Next()
	}
}

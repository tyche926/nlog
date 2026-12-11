// Package controller HTTP 处理层：参数解析校验 → service → 统一响应。
// 用户身份取自 auth 中间件注入的 user_id。
package controller

import "github.com/gin-gonic/gin"

// userID 从上下文取当前登录用户 ID。
func userID(c *gin.Context) uint64 {
	return uint64(c.GetInt64("user_id"))
}

// bindJSON 解析 JSON body 并校验，失败时写响应并返回 false。
func bindJSON(c *gin.Context, obj any) bool {
	if err := c.ShouldBindJSON(obj); err != nil {
		failBind(c, err)
		return false
	}
	return true
}

// bindQuery 解析 query 参数并校验。
func bindQuery(c *gin.Context, obj any) bool {
	if err := c.ShouldBindQuery(obj); err != nil {
		failBind(c, err)
		return false
	}
	return true
}

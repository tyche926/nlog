package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/tyche926/nlog/internal/dto"
	"github.com/tyche926/nlog/internal/pkg/errcode"
	"github.com/tyche926/nlog/internal/pkg/respond"
	"github.com/tyche926/nlog/internal/service"
)

type TokenController struct{ svc *service.TokenService }

func NewTokenController(svc *service.TokenService) *TokenController {
	return &TokenController{svc: svc}
}

// Create 创建 API Token：明文仅在本次响应中返回一次，服务端只存哈希。
func (ctl *TokenController) Create(c *gin.Context) {
	var req dto.CreateTokenReq
	if !bindJSON(c, &req) {
		return
	}
	plaintext, t, err := ctl.svc.CreateToken(c.Request.Context(), userID(c), req.Name, req.ExpiresInDays)
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.Created(c, "创建成功，明文 Token 仅显示一次，请妥善保存", gin.H{
		"id":         t.ID,
		"name":       t.Name,
		"token":      plaintext,
		"expires_at": t.ExpiresAt,
		"created_at": t.CreatedAt,
	})
}

// List 列出当前用户的 API Token（不含任何 secret）。
func (ctl *TokenController) List(c *gin.Context) {
	list, err := ctl.svc.ListTokens(c.Request.Context(), userID(c))
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OK(c, gin.H{"list": list})
}

// Delete 删除自己的 API Token。
func (ctl *TokenController) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respond.Fail(c, errcode.BadRequest("令牌ID无效"))
		return
	}
	if err := ctl.svc.DeleteToken(c.Request.Context(), userID(c), id); err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OKWithMsg(c, "已删除", nil)
}

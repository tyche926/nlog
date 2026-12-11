package controller

import (
	"github.com/gin-gonic/gin"

	"github.com/tyche926/nlog/internal/dto"
	"github.com/tyche926/nlog/internal/pkg/respond"
	"github.com/tyche926/nlog/internal/service"
)

type AuthController struct{ svc *service.AuthService }

func NewAuthController(svc *service.AuthService) *AuthController { return &AuthController{svc: svc} }

type userOut struct {
	ID       uint64 `json:"id"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
}

func (ctl *AuthController) Register(c *gin.Context) {
	var req dto.RegisterReq
	if !bindJSON(c, &req) {
		return
	}
	tp, u, err := ctl.svc.Register(c.Request.Context(), req.Nickname, req.Email, req.Password)
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.Created(c, "注册成功", gin.H{
		"user": userOut{ID: u.ID, Nickname: u.Nickname, Email: u.Email}, "token": tp,
	})
}

func (ctl *AuthController) Login(c *gin.Context) {
	var req dto.LoginReq
	if !bindJSON(c, &req) {
		return
	}
	tp, u, err := ctl.svc.Login(c.Request.Context(), req.Email, req.Password, req.RememberMe)
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OKWithMsg(c, "登录成功", gin.H{
		"user": userOut{ID: u.ID, Nickname: u.Nickname, Email: u.Email}, "token": tp,
	})
}

func (ctl *AuthController) Refresh(c *gin.Context) {
	var req dto.RefreshReq
	if !bindJSON(c, &req) {
		return
	}
	tp, err := ctl.svc.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OKWithMsg(c, "令牌刷新成功", tp)
}

func (ctl *AuthController) Logout(c *gin.Context) {
	ctl.svc.Logout(c.Request.Context(), c.GetString("token_id"))
	respond.OKWithMsg(c, "退出成功", nil)
}

package controller

import (
	"github.com/gin-gonic/gin"

	"github.com/tyche926/nlog/internal/dto"
	"github.com/tyche926/nlog/internal/pkg/respond"
	"github.com/tyche926/nlog/internal/service"
)

type TrashController struct{ svc *service.TrashService }

func NewTrashController(svc *service.TrashService) *TrashController { return &TrashController{svc: svc} }

func (ctl *TrashController) List(c *gin.Context) {
	var req dto.TrashListReq
	if !bindQuery(c, &req) {
		return
	}
	result, err := ctl.svc.List(c.Request.Context(), userID(c), req.Type, req.Keyword, req.Page, req.PageSize)
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OK(c, result)
}

func (ctl *TrashController) Restore(c *gin.Context) {
	var req dto.TrashActionReq
	if !bindJSON(c, &req) {
		return
	}
	restored, failed, failedItems := ctl.svc.Restore(c.Request.Context(), userID(c), req.Items)
	if failed > 0 {
		c.JSON(400, gin.H{"code": 400, "msg": "部分项目恢复失败",
			"data": gin.H{"restored_count": restored, "failed_count": failed, "failed_items": failedItems}})
		return
	}
	respond.OKWithMsg(c, "恢复成功", gin.H{"restored_count": restored, "failed_count": 0})
}

func (ctl *TrashController) DeleteForever(c *gin.Context) {
	var req dto.TrashActionReq
	if !bindJSON(c, &req) {
		return
	}
	deleted, err := ctl.svc.DeleteForever(c.Request.Context(), userID(c), req.Items)
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OKWithMsg(c, "已彻底删除", gin.H{"deleted_count": deleted})
}

func (ctl *TrashController) Empty(c *gin.Context) {
	notes, notebooks, err := ctl.svc.Empty(c.Request.Context(), userID(c))
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OKWithMsg(c, "回收站已清空", gin.H{
		"deleted_notes_count": notes, "deleted_notebooks_count": notebooks,
	})
}

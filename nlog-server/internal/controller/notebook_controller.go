package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/tyche926/nlog/internal/dto"
	"github.com/tyche926/nlog/internal/pkg/errcode"
	"github.com/tyche926/nlog/internal/pkg/respond"
	"github.com/tyche926/nlog/internal/service"
)

type NotebookController struct{ svc *service.NotebookService }

func NewNotebookController(svc *service.NotebookService) *NotebookController {
	return &NotebookController{svc: svc}
}

func (ctl *NotebookController) Tree(c *gin.Context) {
	tree, err := ctl.svc.Tree(c.Request.Context(), userID(c))
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OK(c, gin.H{"tree": tree})
}

func (ctl *NotebookController) Create(c *gin.Context) {
	var req dto.CreateNotebookReq
	if !bindJSON(c, &req) {
		return
	}
	nb, err := ctl.svc.Create(c.Request.Context(), userID(c), req.Name, req.ParentID)
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.Created(c, "创建成功", gin.H{
		"id": nb.ID, "name": nb.Name, "parent_id": nb.ParentID,
		"sort_order": nb.SortOrder, "note_count": nb.NoteCount, "created_at": nb.CreatedAt,
	})
}

func (ctl *NotebookController) Rename(c *gin.Context) {
	var req dto.RenameNotebookReq
	if !bindJSON(c, &req) {
		return
	}
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := ctl.svc.Rename(c.Request.Context(), userID(c), id, req.Name); err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OKWithMsg(c, "重命名成功", nil)
}

func (ctl *NotebookController) Sort(c *gin.Context) {
	var req dto.SortNotebookReq
	if !bindJSON(c, &req) {
		return
	}
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := ctl.svc.Sort(c.Request.Context(), userID(c), id, req.SortOrder, req.ParentID); err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OKWithMsg(c, "排序成功", nil)
}

func (ctl *NotebookController) Trash(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respond.Fail(c, errcode.BadRequest("目录ID无效"))
		return
	}
	moved, err := ctl.svc.Trash(c.Request.Context(), userID(c), id)
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OKWithMsg(c, "已移入回收站", gin.H{"moved_notes_count": moved})
}

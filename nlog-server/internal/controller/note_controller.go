package controller

import (
	"encoding/json"
	"io"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/tyche926/nlog/internal/dto"
	"github.com/tyche926/nlog/internal/pkg/errcode"
	"github.com/tyche926/nlog/internal/pkg/respond"
	"github.com/tyche926/nlog/internal/repository"
	"github.com/tyche926/nlog/internal/service"
)

type NoteController struct {
	svc *service.NoteService
}

func NewNoteController(svc *service.NoteService) *NoteController { return &NoteController{svc: svc} }

func (ctl *NoteController) List(c *gin.Context) {
	var req dto.NoteListReq
	if !bindQuery(c, &req) {
		return
	}
	f := repository.NoteListFilter{
		NotebookID: req.NotebookID, IsKnowledge: req.IsKnowledge, Keyword: req.Keyword,
		SortBy: req.SortBy, SortOrder: req.SortOrder, Page: req.Page, PageSize: req.PageSize,
	}
	result, err := ctl.svc.List(c.Request.Context(), userID(c), f)
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OK(c, result)
}

func (ctl *NoteController) Detail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respond.Fail(c, errcode.BadRequest("笔记ID无效"))
		return
	}
	d, err := ctl.svc.Detail(c.Request.Context(), userID(c), id)
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OK(c, d)
}

func (ctl *NoteController) Create(c *gin.Context) {
	var req dto.CreateNoteReq
	if !bindJSON(c, &req) {
		return
	}
	n, err := ctl.svc.Create(c.Request.Context(), userID(c), req.Title, req.Content, req.NotebookID, req.IsKnowledge)
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.Created(c, "创建成功", gin.H{
		"id": n.ID, "title": n.Title, "notebook_id": n.NotebookID,
		"is_knowledge": n.IsKnowledge, "version": n.Version, "created_at": n.CreatedAt,
	})
}

func (ctl *NoteController) Update(c *gin.Context) {
	var req dto.UpdateNoteReq
	if !bindJSON(c, &req) {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respond.Fail(c, errcode.BadRequest("笔记ID无效"))
		return
	}
	n, err := ctl.svc.Update(c.Request.Context(), userID(c), id,
		req.Title, req.Content, req.NotebookID, req.IsKnowledge, req.Version)
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OKWithMsg(c, "更新成功", gin.H{
		"id": n.ID, "title": n.Title, "notebook_id": n.NotebookID,
		"version": n.Version, "updated_at": n.UpdatedAt,
	})
}

func (ctl *NoteController) Move(c *gin.Context) {
	var req dto.MoveNoteReq
	if !bindJSON(c, &req) {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respond.Fail(c, errcode.BadRequest("笔记ID无效"))
		return
	}
	if err := ctl.svc.Move(c.Request.Context(), userID(c), id, req.NotebookID); err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OKWithMsg(c, "移动成功", gin.H{"id": id, "notebook_id": req.NotebookID, "updated_at": time.Now()})
}

func (ctl *NoteController) Trash(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respond.Fail(c, errcode.BadRequest("笔记ID无效"))
		return
	}
	if err := ctl.svc.Trash(c.Request.Context(), userID(c), id); err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OKWithMsg(c, "已移入回收站", nil)
}

// Import 批量导入 Markdown（multipart/form-data）。
// 字段：files[]（.md 文件，≤100个，单个≤64KB）；notebook_id（目标目录，0=未分类）；
// titles（可选，JSON 字符串数组，与 files 顺序一一对应，提供用户重命名标题）。
func (ctl *NoteController) Import(c *gin.Context) {
	notebookID, _ := strconv.ParseUint(c.PostForm("notebook_id"), 10, 64)

	form, err := c.MultipartForm()
	if err != nil {
		respond.Fail(c, errcode.BadRequest("请选择要导入的 Markdown 文件"))
		return
	}
	files := form.File["files"]
	if len(files) == 0 {
		respond.Fail(c, errcode.BadRequest("请选择要导入的 Markdown 文件"))
		return
	}
	// 可选的标题重命名映射（与文件顺序一一对应）
	var titles []string
	if raw := c.PostForm("titles"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &titles)
	}

	maxBytes := int64(service.ImportMaxFileBytes())
	imported := make([]service.ImportedFile, 0, len(files))
	for i, fh := range files {
		f, oerr := fh.Open()
		if oerr != nil {
			respond.Fail(c, errcode.Internal("读取文件失败: %v", oerr))
			return
		}
		content, rerr := io.ReadAll(io.LimitReader(f, maxBytes+1))
		f.Close()
		if rerr != nil {
			respond.Fail(c, errcode.Internal("读取文件失败: %v", rerr))
			return
		}
		title := ""
		if i < len(titles) {
			title = titles[i]
		}
		imported = append(imported, service.ImportedFile{Name: fh.Filename, Title: title, Content: content})
	}

	result, err := ctl.svc.ImportMarkdown(c.Request.Context(), userID(c), notebookID, imported)
	if err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OKWithMsg(c, "导入完成", result)
}

package controller

import (
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/tyche926/nlog/internal/config"
	"github.com/tyche926/nlog/internal/dto"
	"github.com/tyche926/nlog/internal/model"
	"github.com/tyche926/nlog/internal/pkg/errcode"
	"github.com/tyche926/nlog/internal/pkg/export"
	"github.com/tyche926/nlog/internal/pkg/respond"
	"github.com/tyche926/nlog/internal/queue"
	"github.com/tyche926/nlog/internal/service"
)

type ExportController struct {
	cfg      *config.Config
	noteSvc  *service.NoteService
	exportSvc *service.ExportService
}

func NewExportController(cfg *config.Config, noteSvc *service.NoteService, exportSvc *service.ExportService) *ExportController {
	return &ExportController{cfg: cfg, noteSvc: noteSvc, exportSvc: exportSvc}
}

// Single 单篇导出：GET /notes/:id/export?format=md|html（pdf 已注释停用）
func (ctl *ExportController) Single(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respond.Fail(c, errcode.BadRequest("笔记ID无效"))
		return
	}
	format := c.Query("format")
	if format != "md" && format != "html" { // PDF 导出已注释停用（裁剪镜像 Chromium 依赖）
		respond.Fail(c, errcode.BadRequest("不支持的导出格式，仅支持 md/html"))
		return
	}
	// 复用详情服务（含 404/403 语义与缓存）
	d, err := ctl.noteSvc.Detail(c.Request.Context(), userID(c), id)
	if err != nil {
		respond.Fail(c, err)
		return
	}

	stamp := time.Now().Format("20060102150405")
	base := export.SanitizeFilename(d.Title) + "_" + stamp

	switch format {
	case "md":
		serveFile(c, []byte(d.Content), "text/markdown; charset=utf-8", base+".md")
	case "html":
		serveFile(c, export.BuildHTML(d.Title, d.ContentHTML, time.Now()), "text/html; charset=utf-8", base+".html")
	// // PDF 导出已注释停用（裁剪镜像 Chromium 依赖），恢复方式见 internal/pkg/export/pdf.go 顶部说明
	// case "pdf":
	// 	out := filepath.Join(ctl.cfg.ExportDir, "tmp_"+base+".pdf")
	// 	defer os.Remove(out)
	// 	if err := export.RenderPDF(c.Request.Context(),
	// 		export.BuildHTML(d.Title, d.ContentHTML, time.Now()), out, ctl.cfg.ChromeBin); err != nil {
	// 		respond.Fail(c, errcode.BadRequest("%s", err.Error()))
	// 		return
	// 	}
	// 	data, rerr := os.ReadFile(out)
	// 	if rerr != nil {
	// 		respond.Fail(c, errcode.Internal("读取PDF失败: %v", rerr))
	// 		return
	// 	}
	// 	serveFile(c, data, "application/pdf", base+".pdf")
	}
}

// CreateTask 批量导出：≤阈值同步打包直接下载；>阈值创建异步任务返回 202。
func (ctl *ExportController) CreateTask(c *gin.Context) {
	var req dto.CreateExportTaskReq
	if !bindJSON(c, &req) {
		return
	}
	uid := userID(c)
	ctx := c.Request.Context()

	if req.Scope == "selected" && len(req.NoteIDs) == 0 {
		respond.Fail(c, errcode.BadRequest("请先选择要导出的笔记"))
		return
	}

	total, err := ctl.exportSvc.CountForScope(ctx, uid, &req)
	if err != nil {
		respond.Fail(c, err)
		return
	}
	if total == 0 {
		respond.Fail(c, errcode.BadRequest("没有可导出的笔记"))
		return
	}
	if total > ctl.cfg.ExportMaxCount {
		respond.Fail(c, errcode.BadRequest("单次最多导出%d篇笔记，请分批导出", ctl.cfg.ExportMaxCount))
		return
	}

	// 同步路径：内存打包直接下载
	if total <= ctl.cfg.ExportSyncThreshold {
		notes, lerr := ctl.exportSvc.LoadNotesForScope(ctx, uid, req.Scope, req.NoteIDs, req.NotebookID, req.IncludeChildren)
		if lerr != nil {
			respond.Fail(c, lerr)
			return
		}
		data, gerr := ctl.exportSvc.BuildSync(ctx, uid, notes, req.Format)
		if gerr != nil {
			respond.Fail(c, gerr)
			return
		}
		stamp := time.Now().Format("20060102150405")
		if req.Format == "json" {
			serveFile(c, data, "application/json", "notes_backup_"+stamp+".json")
		} else {
			serveFile(c, data, "application/zip", "notes_backup_"+stamp+".zip")
		}
		return
	}

	// 异步路径：创建任务并入队
	task, terr := ctl.exportSvc.CreateTask(ctx, uid, &req, total)
	if terr != nil {
		respond.Fail(c, terr)
		return
	}
	queue.ExportQueue <- *task
	respond.FailAccepted(c, "导出任务已创建", gin.H{
		"task_no": task.TaskNo, "status": task.Status, "total_count": task.TotalCount,
	})
}

// TaskStatus 查询异步任务状态（轮询）。
func (ctl *ExportController) TaskStatus(c *gin.Context) {
	task, ok := ctl.getTask(c)
	if !ok {
		return
	}
	respond.OK(c, gin.H{
		"task_no": task.TaskNo, "scope": task.Scope, "format": task.Format,
		"status": task.Status, "total_count": task.TotalCount, "completed_count": task.CompletedCount,
		"file_name": task.FileName, "file_size": task.FileSize, "error_msg": task.ErrorMsg,
		"expires_at": task.ExpiresAt, "created_at": task.CreatedAt,
	})
}

// Download 下载任务产物。
func (ctl *ExportController) Download(c *gin.Context) {
	task, ok := ctl.getTask(c)
	if !ok {
		return
	}
	if task.Status != "done" {
		respond.Fail(c, errcode.Conflict("导出任务尚未完成"))
		return
	}
	if task.ExpiresAt != nil && time.Now().After(*task.ExpiresAt) {
		respond.Fail(c, errcode.New(410, 410, "下载链接已过期，请重新导出"))
		return
	}
	data, err := ctl.exportSvc.ReadTaskFile(task)
	if err != nil {
		respond.Fail(c, errcode.Internal("读取导出文件失败: %v", err))
		return
	}
	contentType := "application/zip"
	if task.Format == "json" {
		contentType = "application/json"
	}
	serveFile(c, data, contentType, task.FileName)
}

// DeleteTask 删除导出记录与文件。
func (ctl *ExportController) DeleteTask(c *gin.Context) {
	task, ok := ctl.getTask(c)
	if !ok {
		return
	}
	if err := ctl.exportSvc.DeleteTask(task); err != nil {
		respond.Fail(c, err)
		return
	}
	respond.OKWithMsg(c, "已删除", nil)
}

func (ctl *ExportController) getTask(c *gin.Context) (*model.ExportTask, bool) {
	task, err := ctl.exportSvc.GetTask(c.Request.Context(), userID(c), c.Param("task_no"))
	if err != nil {
		respond.Fail(c, err)
		return nil, false
	}
	return task, true
}

// serveFile 输出文件流；文件名含中文时按 RFC 5987 编码。
func serveFile(c *gin.Context, data []byte, contentType, filename string) {
	asciiName := export.SanitizeFilename(strings.ToValidUTF8(filename, ""))
	var sb strings.Builder
	for _, r := range asciiName {
		if r <= 127 {
			sb.WriteRune(r)
		}
	}
	if sb.Len() == 0 {
		sb.WriteString("export" + filepath.Ext(filename))
	}
	c.Header("Content-Disposition",
		`attachment; filename="`+sb.String()+`"; filename*=UTF-8''`+url.PathEscape(filename))
	c.Data(http.StatusOK, contentType, data)
}

// Package mcp 内嵌 MCP Server（Streamable HTTP）。
// 将笔记/目录能力以 MCP tools 形式暴露给 AI 客户端（如 MCP Inspector、Claude 等），
// 全部委托给现有 note/notebook service，不引入新的存储逻辑。
// 鉴权：外层 APITokenAuth 中间件校验 API Token，并把 user_id 注入请求上下文，
// 工具处理函数按请求读取，保证每个 token 只能访问对应用户的数据。
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	mcpgo "github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/tyche926/nlog/internal/middleware"
	"github.com/tyche926/nlog/internal/pkg/errcode"
	"github.com/tyche926/nlog/internal/pkg/version"
	"github.com/tyche926/nlog/internal/repository"
	"github.com/tyche926/nlog/internal/service"
)

const (
	noteContentMaxBytes  = 65535 // 与 notes.content TEXT 上限一致
	noteTitleMaxRunes    = 200   // 与 notes.title VARCHAR(200) 一致
	notebookNameMaxRunes = 50    // 与 notebooks.name VARCHAR(50) 一致
)

// Server MCP Server：按请求从上下文取 userID 后委托 service。
type Server struct {
	noteSvc   *service.NoteService
	notebkSvc *service.NotebookService
}

// NewStreamableHTTPHandler 构建 /mcp 端点的 http.Handler（外层需套 APITokenAuth 中间件）。
func NewStreamableHTTPHandler(noteSvc *service.NoteService, notebkSvc *service.NotebookService) http.Handler {
	s := &Server{noteSvc: noteSvc, notebkSvc: notebkSvc}
	srv := server.NewMCPServer("nlog", version.Version,
		server.WithInstructions("nlog 笔记服务：可浏览目录与笔记列表、按关键词搜索、读取完整内容，以及新建/更新笔记和目录、删除目录（移入回收站）。"),
	)
	s.register(srv)
	return server.NewStreamableHTTPServer(srv)
}

// register 注册全部 tools（中文 description + 输入 schema）。
func (s *Server) register(srv *server.MCPServer) {
	srv.AddTool(mcpgo.NewTool("list_notebooks",
		mcpgo.WithDescription("获取用户的笔记目录树（含子目录层级与各目录笔记数）"),
	), s.listNotebooks)

	srv.AddTool(mcpgo.NewTool("list_notes",
		mcpgo.WithDescription("分页列出笔记（按更新时间倒序），返回 id、标题、所属目录与更新时间"),
		mcpgo.WithNumber("notebook_id", mcpgo.Description("目录ID，不传=全部目录；0=未分类")),
		mcpgo.WithNumber("page", mcpgo.Description("页码，默认 1")),
		mcpgo.WithNumber("page_size", mcpgo.Description("每页数量，默认 20，最大 50")),
	), s.listNotes)

	srv.AddTool(mcpgo.NewTool("search_notes",
		mcpgo.WithDescription("按关键词搜索笔记标题，返回匹配笔记的 id、标题、摘要与更新时间"),
		mcpgo.WithString("keyword", mcpgo.Required(), mcpgo.Description("搜索关键词（匹配标题）")),
		mcpgo.WithNumber("limit", mcpgo.Description("返回条数上限，默认 10，最大 50")),
	), s.searchNotes)

	srv.AddTool(mcpgo.NewTool("get_note",
		mcpgo.WithDescription("读取笔记的完整 Markdown 内容与元信息（目录、版本、更新时间等）"),
		mcpgo.WithString("note_id", mcpgo.Required(), mcpgo.Description("笔记ID")),
	), s.getNote)

	srv.AddTool(mcpgo.NewTool("create_note",
		mcpgo.WithDescription("新建 Markdown 笔记，返回新笔记 id"),
		mcpgo.WithString("title", mcpgo.Required(), mcpgo.Description("笔记标题，不超过200字符")),
		mcpgo.WithString("content_md", mcpgo.Description("Markdown 正文，不超过 64KB，不传=空笔记")),
		mcpgo.WithString("notebook_id", mcpgo.Description("目标目录ID，不传或0=未分类")),
	), s.createNote)

	srv.AddTool(mcpgo.NewTool("update_note",
		mcpgo.WithDescription("更新笔记的标题和/或 Markdown 正文，未提供的字段保持不变"),
		mcpgo.WithString("note_id", mcpgo.Required(), mcpgo.Description("笔记ID")),
		mcpgo.WithString("title", mcpgo.Description("新标题，不传=保持不变")),
		mcpgo.WithString("content_md", mcpgo.Description("新 Markdown 正文，不传=保持不变")),
	), s.updateNote)

	srv.AddTool(mcpgo.NewTool("create_notebook",
		mcpgo.WithDescription("新建笔记目录，返回新目录 id"),
		mcpgo.WithString("name", mcpgo.Required(), mcpgo.Description("目录名称，不超过50字符")),
		mcpgo.WithString("parent_id", mcpgo.Description("父目录ID，不传或0=根级目录")),
	), s.createNotebook)

	srv.AddTool(mcpgo.NewTool("delete_notebook",
		mcpgo.WithDescription("删除目录（移入回收站，30 天后自动清理）。目录下的笔记将移动到\"未分类\"，返回移动的笔记数。恢复需到 Web 前端回收站操作，注意笔记不会随目录一起恢复"),
		mcpgo.WithNumber("notebook_id", mcpgo.Required(), mcpgo.Description("要删除的目录ID")),
	), s.deleteNotebook)
}

// ---- 工具处理函数 ----

func (s *Server) listNotebooks(ctx context.Context, req mcpgo.CallToolRequest) (*mcpgo.CallToolResult, error) {
	uid, r := requireUser(ctx)
	if r != nil {
		return r, nil
	}
	tree, err := s.notebkSvc.Tree(ctx, uid)
	if err != nil {
		return toolResultErr(err)
	}
	return toolResultJSON(map[string]any{"tree": tree})
}

func (s *Server) listNotes(ctx context.Context, req mcpgo.CallToolRequest) (*mcpgo.CallToolResult, error) {
	uid, r := requireUser(ctx)
	if r != nil {
		return r, nil
	}
	filter := repository.NoteListFilter{
		Page:      int(req.GetFloat("page", 1)),
		PageSize:  int(req.GetFloat("page_size", 20)),
		SortBy:    "updated_at",
		SortOrder: "desc",
	}
	if _, ok := req.GetArguments()["notebook_id"]; ok {
		nbID := uint64(req.GetFloat("notebook_id", 0))
		filter.NotebookID = &nbID
	}
	result, err := s.noteSvc.List(ctx, uid, filter)
	if err != nil {
		return toolResultErr(err)
	}
	return toolResultJSON(map[string]any{"list": noteBriefs(result.List), "pagination": result.Pagination})
}

func (s *Server) searchNotes(ctx context.Context, req mcpgo.CallToolRequest) (*mcpgo.CallToolResult, error) {
	uid, r := requireUser(ctx)
	if r != nil {
		return r, nil
	}
	kw := strings.TrimSpace(req.GetString("keyword", ""))
	if kw == "" {
		return toolResultErr(errcode.BadRequest("keyword 不能为空"))
	}
	result, err := s.noteSvc.List(ctx, uid, repository.NoteListFilter{
		Page:      1,
		PageSize:  int(req.GetFloat("limit", 10)),
		Keyword:   kw,
		SortBy:    "updated_at",
		SortOrder: "desc",
	})
	if err != nil {
		return toolResultErr(err)
	}
	type matchItem struct {
		ID        uint64    `json:"id"`
		Title     string    `json:"title"`
		Summary   string    `json:"summary"`
		UpdatedAt time.Time `json:"updated_at"`
	}
	list := make([]matchItem, 0, len(result.List))
	for _, row := range result.List {
		list = append(list, matchItem{ID: row.ID, Title: row.Title, Summary: row.Summary, UpdatedAt: row.UpdatedAt})
	}
	return toolResultJSON(map[string]any{"list": list, "total": result.Pagination.Total})
}

func (s *Server) getNote(ctx context.Context, req mcpgo.CallToolRequest) (*mcpgo.CallToolResult, error) {
	uid, r := requireUser(ctx)
	if r != nil {
		return r, nil
	}
	noteID := uint64(req.GetFloat("note_id", 0))
	if noteID == 0 {
		return toolResultErr(errcode.BadRequest("note_id 不能为空"))
	}
	d, err := s.noteSvc.Detail(ctx, uid, noteID)
	if err != nil {
		return toolResultErr(err)
	}
	return toolResultJSON(map[string]any{
		"id":            d.ID,
		"notebook_id":   d.NotebookID,
		"notebook_name": d.NotebookName,
		"title":         d.Title,
		"content_md":    d.Content,
		"summary":       d.Summary,
		"version":       d.Version,
		"created_at":    d.CreatedAt,
		"updated_at":    d.UpdatedAt,
	})
}

func (s *Server) createNote(ctx context.Context, req mcpgo.CallToolRequest) (*mcpgo.CallToolResult, error) {
	uid, r := requireUser(ctx)
	if r != nil {
		return r, nil
	}
	title, err := req.RequireString("title")
	if err != nil {
		return toolResultErr(errcode.BadRequest("title 不能为空"))
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return toolResultErr(errcode.BadRequest("title 不能为空"))
	}
	if r := []rune(title); len(r) > noteTitleMaxRunes {
		return toolResultErr(errcode.BadRequest("标题不能超过%d个字符", noteTitleMaxRunes))
	}
	content := req.GetString("content_md", "")
	if len(content) > noteContentMaxBytes {
		return toolResultErr(errcode.BadRequest("正文超过 64KB 上限"))
	}
	notebookID := uint64(req.GetFloat("notebook_id", 0))
	n, err := s.noteSvc.Create(ctx, uid, title, content, notebookID, false)
	if err != nil {
		return toolResultErr(err)
	}
	return toolResultJSON(map[string]any{"id": n.ID, "title": n.Title, "notebook_id": n.NotebookID})
}

func (s *Server) updateNote(ctx context.Context, req mcpgo.CallToolRequest) (*mcpgo.CallToolResult, error) {
	uid, r := requireUser(ctx)
	if r != nil {
		return r, nil
	}
	noteID := uint64(req.GetFloat("note_id", 0))
	if noteID == 0 {
		return toolResultErr(errcode.BadRequest("note_id 不能为空"))
	}
	title := strings.TrimSpace(req.GetString("title", ""))
	content := req.GetString("content_md", "")
	if title == "" && content == "" {
		return toolResultErr(errcode.BadRequest("title 与 content_md 至少提供一个"))
	}
	if title != "" && utf8.RuneCountInString(title) > noteTitleMaxRunes {
		return toolResultErr(errcode.BadRequest("标题不能超过%d个字符", noteTitleMaxRunes))
	}
	if content != "" && len(content) > noteContentMaxBytes {
		return toolResultErr(errcode.BadRequest("正文超过 64KB 上限"))
	}
	// Update 带乐观锁：先取当前版本与未修改字段的现值再整行提交
	old, err := s.noteSvc.Detail(ctx, uid, noteID)
	if err != nil {
		return toolResultErr(err)
	}
	if title == "" {
		title = old.Title
	}
	if content == "" {
		content = old.Content
	}
	n, err := s.noteSvc.Update(ctx, uid, noteID, title, content, old.NotebookID, old.IsKnowledge, old.Version)
	if err != nil {
		return toolResultErr(err)
	}
	return toolResultJSON(map[string]any{"id": n.ID, "title": n.Title, "version": n.Version, "updated_at": n.UpdatedAt})
}

func (s *Server) createNotebook(ctx context.Context, req mcpgo.CallToolRequest) (*mcpgo.CallToolResult, error) {
	uid, r := requireUser(ctx)
	if r != nil {
		return r, nil
	}
	name, err := req.RequireString("name")
	if err != nil {
		return toolResultErr(errcode.BadRequest("name 不能为空"))
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return toolResultErr(errcode.BadRequest("name 不能为空"))
	}
	if r := []rune(name); len(r) > notebookNameMaxRunes {
		return toolResultErr(errcode.BadRequest("目录名称不能超过%d个字符", notebookNameMaxRunes))
	}
	nb, err := s.notebkSvc.Create(ctx, uid, name, uint64(req.GetFloat("parent_id", 0)))
	if err != nil {
		return toolResultErr(err)
	}
	return toolResultJSON(map[string]any{"id": nb.ID, "name": nb.Name, "parent_id": nb.ParentID})
}

func (s *Server) deleteNotebook(ctx context.Context, req mcpgo.CallToolRequest) (*mcpgo.CallToolResult, error) {
	uid, r := requireUser(ctx)
	if r != nil {
		return r, nil
	}
	notebookID := uint64(req.GetFloat("notebook_id", 0))
	if notebookID == 0 {
		return toolResultErr(errcode.BadRequest("notebook_id 不能为空"))
	}
	moved, err := s.notebkSvc.Trash(ctx, uid, notebookID)
	if err != nil {
		return toolResultErr(err)
	}
	return toolResultJSON(map[string]any{"deleted": true, "notebook_id": notebookID, "moved_notes_count": moved})
}

// ---- 辅助 ----

// requireUser 从请求上下文取 APITokenAuth 注入的用户 ID；未注入时返回错误结果。
func requireUser(ctx context.Context) (uint64, *mcpgo.CallToolResult) {
	if uid, ok := middleware.UserIDFromRequestContext(ctx); ok {
		return uid, nil
	}
	r, _ := toolResultErr(errcode.ErrUnauthorized)
	return 0, r
}

// toolResultErr 把业务错误（*errcode.Error 等）转为 MCP 工具错误结果（isError=true）。
func toolResultErr(err error) (*mcpgo.CallToolResult, error) {
	return mcpgo.NewToolResultError(err.Error()), nil
}

// toolResultJSON 把结果序列化为 JSON 文本返回。
func toolResultJSON(v any) (*mcpgo.CallToolResult, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return mcpgo.NewToolResultError(fmt.Sprintf("序列化结果失败: %v", err)), nil
	}
	return mcpgo.NewToolResultText(string(data)), nil
}

// noteBriefs 列表行投影为 MCP 精简结构（id+标题+目录+更新时间）。
func noteBriefs(rows []repository.NoteListRow) []map[string]any {
	list := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		list = append(list, map[string]any{
			"id":            row.ID,
			"title":         row.Title,
			"notebook_id":   row.NotebookID,
			"notebook_name": row.NotebookName,
			"updated_at":    row.UpdatedAt,
		})
	}
	return list
}

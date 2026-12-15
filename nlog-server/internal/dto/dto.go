// Package dto 请求/响应结构定义。
package dto

// ---- 通用分页 ----

type Pagination struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

// ---- 认证 ----

type RegisterReq struct {
	Nickname string `json:"nickname" binding:"required,max=50"`
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=8,max=64"`
}

type LoginReq struct {
	Email      string `json:"email" binding:"required,email,max=255"`
	Password   string `json:"password" binding:"required,min=8,max=64"`
	RememberMe bool   `json:"remember_me"`
}

type RefreshReq struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// ---- 目录 ----

type CreateNotebookReq struct {
	Name     string `json:"name" binding:"required,max=30"`
	ParentID uint64 `json:"parent_id"`
}

type RenameNotebookReq struct {
	Name string `json:"name" binding:"required,max=30"`
}

type SortNotebookReq struct {
	SortOrder uint32 `json:"sort_order"`
	ParentID  uint64 `json:"parent_id"`
}

// ---- 笔记 ----

type NoteListReq struct {
	Page        int    `form:"page"`
	PageSize    int    `form:"page_size"`
	NotebookID  *uint64 `form:"notebook_id"` // 不传=全部；0=未分类
	IsKnowledge *bool  `form:"is_knowledge"`
	Keyword     string `form:"keyword"`
	SortBy      string `form:"sort_by" binding:"omitempty,oneof=updated_at created_at"`
	SortOrder   string `form:"sort_order" binding:"omitempty,oneof=desc asc"`
}

type CreateNoteReq struct {
	Title       string `json:"title" binding:"required,max=200"`
	Content     string `json:"content" binding:"max=10000"`
	NotebookID  uint64 `json:"notebook_id"`
	IsKnowledge bool   `json:"is_knowledge"`
}

type UpdateNoteReq struct {
	Title       string `json:"title" binding:"required,max=200"`
	Content     string `json:"content" binding:"max=10000"`
	NotebookID  uint64 `json:"notebook_id"`
	IsKnowledge bool   `json:"is_knowledge"`
	Version     int    `json:"version" binding:"required,min=1"`
}

type MoveNoteReq struct {
	NotebookID uint64 `json:"notebook_id" binding:"required"`
}

// ---- 回收站 ----

type TrashItemType string

const (
	TrashTypeNote    TrashItemType = "note"
	TrashTypeNotebook TrashItemType = "notebook"
)

type TrashItem struct {
	Type TrashItemType `json:"type" binding:"required,oneof=note notebook"`
	ID   uint64        `json:"id" binding:"required"`
}

type TrashActionReq struct {
	Items []TrashItem `json:"items" binding:"required,min=1,max=100,dive"`
}

type TrashListReq struct {
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
	Type     string `form:"type" binding:"omitempty,oneof=note notebook"`
	Keyword  string `form:"keyword"`
}

// ---- 导出 ----

type CreateExportTaskReq struct {
	Scope           string  `json:"scope" binding:"required,oneof=selected notebook all"`
	Format          string  `json:"format" binding:"required,oneof=md html json"`
	NoteIDs         []uint64 `json:"note_ids"`
	NotebookID      uint64  `json:"notebook_id"`
	IncludeChildren bool    `json:"include_children"`
}

// ---- API Token（MCP 鉴权）----

type CreateTokenReq struct {
	Name          string `json:"name" binding:"required,max=64"`
	ExpiresInDays int    `json:"expires_in_days" binding:"required,min=1,max=30"`
}

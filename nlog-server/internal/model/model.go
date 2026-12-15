// Package model 数据库模型。软删除统一采用 gorm.DeletedAt（deleted_at）+ status 双字段：
// 正常查询自动过滤 deleted_at IS NULL；回收站查询用 Unscoped() + deleted_at IS NOT NULL。
package model

import (
	"time"

	"gorm.io/gorm"
)

const (
	StatusNormal = 1 // 正常
	StatusTrash  = 2 // 回收站
)

type User struct {
	ID           uint64         `gorm:"primaryKey" json:"id"`
	Nickname     string         `gorm:"size:50;not null" json:"nickname"`
	Email        string         `gorm:"size:255;not null;uniqueIndex:uk_email" json:"email"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"`
	AvatarURL    string         `gorm:"size:500" json:"avatar_url"`
	Status       int8           `gorm:"not null;default:1" json:"status"` // 1正常 2禁用
	LastLoginAt  *time.Time     `json:"last_login_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (User) TableName() string { return "users" }

type Notebook struct {
	ID        uint64         `gorm:"primaryKey" json:"id"`
	UserID    uint64         `gorm:"not null;index:idx_user_parent_status" json:"user_id"`
	ParentID  uint64         `gorm:"not null;default:0;index:idx_user_parent_status" json:"parent_id"` // 0=根级目录
	Name      string         `gorm:"size:50;not null" json:"name"`
	SortOrder uint32         `gorm:"not null;default:0" json:"sort_order"`
	NoteCount uint32         `gorm:"not null;default:0" json:"note_count"` // 冗余计数，事务维护
	Status    int8           `gorm:"not null;default:1" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Children  []*Notebook    `gorm:"-" json:"children,omitempty"` // 树构建用，不入库
}

func (Notebook) TableName() string { return "notebooks" }

type Note struct {
	ID          uint64         `gorm:"primaryKey" json:"id"`
	UserID      uint64         `gorm:"not null;index:idx_user_notebook_status_updated" json:"user_id"`
	NotebookID  uint64         `gorm:"not null;default:0;index:idx_user_notebook_status_updated" json:"notebook_id"` // 0=未分类
	Title       string         `gorm:"size:200;not null;default:''" json:"title"`
	Content     string         `gorm:"type:text;not null" json:"content"`
	ContentHTML string         `gorm:"type:mediumtext;not null" json:"content_html"`
	Summary     string         `gorm:"size:200" json:"summary"`
	IsKnowledge bool           `gorm:"not null;default:false;index:idx_user_knowledge" json:"is_knowledge"`
	IndexStatus string         `gorm:"size:20;not null;default:'idle';index:idx_user_knowledge" json:"index_status"` // idle/indexing/done/failed
	ChunkCount  uint32         `gorm:"not null;default:0" json:"chunk_count"`
	Status      int8           `gorm:"not null;default:1" json:"status"`
	Version     int            `gorm:"not null;default:1" json:"version"` // 乐观锁
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Note) TableName() string { return "notes" }

type RefreshToken struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	UserID     uint64    `gorm:"not null;index" json:"user_id"`
	TokenID    string    `gorm:"size:64;not null;uniqueIndex:uk_token_id" json:"token_id"`
	TokenHash  string    `gorm:"size:255;not null" json:"-"` // SHA-256(raw_token)
	DeviceInfo string    `gorm:"size:255" json:"device_info"`
	ExpiresAt  time.Time `gorm:"not null;index" json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`
}

func (RefreshToken) TableName() string { return "refresh_tokens" }

type ExportTask struct {
	ID             uint64    `gorm:"primaryKey" json:"id"`
	TaskNo         string    `gorm:"size:64;not null;uniqueIndex:uk_task_no" json:"task_no"`
	UserID         uint64    `gorm:"not null;index:idx_user_created" json:"user_id"`
	Scope          string    `gorm:"size:20;not null" json:"scope"`  // selected/notebook/all
	Format         string    `gorm:"size:10;not null" json:"format"` // md/html/json
	NotebookID     uint64    `gorm:"not null;default:0" json:"notebook_id"`
	NoteIDs        string    `gorm:"type:text" json:"note_ids"` // JSON 数组，scope=selected 时有效
	TotalCount     int       `gorm:"not null;default:0" json:"total_count"`
	CompletedCount int       `gorm:"not null;default:0" json:"completed_count"`
	Status         string    `gorm:"size:20;not null;default:'pending';index" json:"status"` // pending/processing/done/failed
	FileName       string    `gorm:"size:255" json:"file_name"`
	FilePath       string    `gorm:"size:500" json:"-"`
	FileSize       int64     `gorm:"not null;default:0" json:"file_size"`
	ErrorMsg       string    `gorm:"size:500" json:"error_msg"`
	ExpiresAt      *time.Time `gorm:"index" json:"expires_at"`
	CreatedAt      time.Time `gorm:"index:idx_user_created" json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (ExportTask) TableName() string { return "export_tasks" }

// ApiToken 用户级 API Token（MCP 鉴权用）。
// 明文仅创建时返回一次，库中只存 sha256 hex，接口响应不回显（json:"-"）。
type ApiToken struct {
	ID         uint64     `gorm:"primaryKey" json:"id"`
	UserID     uint64     `gorm:"not null;index:idx_api_tokens_user" json:"user_id"`
	Name       string     `gorm:"size:64;not null" json:"name"`
	TokenHash  string     `gorm:"size:64;not null;uniqueIndex" json:"-"`
	ExpiresAt  time.Time  `gorm:"not null" json:"expires_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (ApiToken) TableName() string { return "api_tokens" }

// NoteChunk 知识库分块模型，v0.1 仅保留表结构定义（向量索引功能后续版本接入）。
type NoteChunk struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	NoteID     uint64    `gorm:"not null;index" json:"note_id"`
	UserID     uint64    `gorm:"not null;index" json:"user_id"`
	ChunkIndex int       `gorm:"not null;default:0" json:"chunk_index"`
	Content    string    `gorm:"type:text;not null" json:"content"`
	TokenCount int       `gorm:"not null;default:0" json:"token_count"`
	VectorID   string    `gorm:"size:128;not null;default:'';uniqueIndex:uk_vector_id" json:"vector_id"`
	CreatedAt  time.Time `json:"created_at"`
}

func (NoteChunk) TableName() string { return "note_chunks" }

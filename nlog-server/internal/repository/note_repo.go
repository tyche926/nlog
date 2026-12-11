package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/tyche926/nlog/internal/model"
)

// NoteListRow 笔记列表行（JOIN 查询扫描结果，不含正文）。
type NoteListRow struct {
	ID           uint64    `json:"id"`
	Title        string    `json:"title"`
	Summary      string    `json:"summary"`
	NotebookID   uint64    `json:"notebook_id"`
	NotebookName string    `json:"notebook_name"`
	IsKnowledge  bool      `json:"is_knowledge"`
	IndexStatus  string    `json:"index_status"`
	ChunkCount   uint64    `json:"chunk_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type NoteRepo struct{ db *gorm.DB }

func NewNoteRepo(db *gorm.DB) *NoteRepo { return &NoteRepo{db: db} }

// NoteListFilter 笔记列表筛选条件。
type NoteListFilter struct {
	NotebookID  *uint64 // nil=全部；0=未分类
	IsKnowledge *bool
	Keyword     string
	SortBy      string // updated_at / created_at
	SortOrder   string // desc / asc
	Page        int
	PageSize    int
}

const noteListColumns = "notes.id, notes.title, notes.summary, notes.notebook_id, " +
	"COALESCE(notebooks.name, '未分类') AS notebook_name, " +
	"notes.is_knowledge, notes.index_status, notes.chunk_count, notes.created_at, notes.updated_at"

func (r *NoteRepo) listQuery(ctx context.Context, userID uint64, f NoteListFilter) *gorm.DB {
	q := r.db.WithContext(ctx).Model(&model.Note{}).
		Select(noteListColumns).
		Joins("LEFT JOIN notebooks ON notebooks.id = notes.notebook_id AND notebooks.deleted_at IS NULL").
		Where("notes.user_id = ?", userID)
	if f.NotebookID != nil {
		q = q.Where("notes.notebook_id = ?", *f.NotebookID)
	}
	if f.IsKnowledge != nil {
		q = q.Where("notes.is_knowledge = ?", *f.IsKnowledge)
	}
	if f.Keyword != "" {
		kw := "%" + strings.TrimSpace(f.Keyword) + "%"
		q = q.Where("notes.title LIKE ?", kw)
	}
	sortBy := "updated_at"
	if f.SortBy == "created_at" {
		sortBy = "created_at"
	}
	order := "DESC"
	if f.SortOrder == "asc" {
		order = "ASC"
	}
	return q.Order("notes." + sortBy + " " + order + ", notes.id DESC")
}

// List 分页查询笔记列表（不含正文）。
func (r *NoteRepo) List(ctx context.Context, userID uint64, f NoteListFilter) ([]NoteListRow, int64, error) {
	var total int64
	if err := r.listQuery(ctx, userID, f).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []NoteListRow
	err := r.listQuery(ctx, userID, f).
		Offset((f.Page - 1) * f.PageSize).Limit(f.PageSize).
		Scan(&list).Error
	return list, total, err
}

// GetByID 查询笔记详情（含正文）。
func (r *NoteRepo) GetByID(ctx context.Context, userID, id uint64) (*model.Note, error) {
	var n model.Note
	err := r.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&n).Error
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// Create 创建笔记；若指定目录则事务内维护 note_count 冗余计数。
func (r *NoteRepo) Create(ctx context.Context, n *model.Note) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(n).Error; err != nil {
			return err
		}
		if n.NotebookID > 0 {
			return tx.Model(&model.Notebook{}).
				Where("id = ?", n.NotebookID).
				UpdateColumn("note_count", gorm.Expr("note_count + 1")).Error
		}
		return nil
	})
}

// Update 按乐观锁版本号更新笔记，返回受影响行数（0 表示版本冲突或不存在）。
func (r *NoteRepo) UpdateWithVersion(ctx context.Context, userID, id uint64, version int, fields map[string]any) (int64, error) {
	fields["version"] = version + 1
	res := r.db.WithContext(ctx).Model(&model.Note{}).
		Where("user_id = ? AND id = ? AND version = ?", userID, id, version).
		Updates(fields)
	return res.RowsAffected, res.Error
}

// MoveTx 事务内移动笔记并同步维护新旧目录 note_count。
func (r *NoteRepo) MoveTx(ctx context.Context, userID, id, fromNotebookID, toNotebookID uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&model.Note{}).
			Where("user_id = ? AND id = ?", userID, id).
			Update("notebook_id", toNotebookID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if fromNotebookID > 0 {
			if err := tx.Model(&model.Notebook{}).
				Where("id = ?", fromNotebookID).
				UpdateColumn("note_count", gorm.Expr("GREATEST(note_count - 1, 0)")).Error; err != nil {
				return err
			}
		}
		if toNotebookID > 0 {
			return tx.Model(&model.Notebook{}).
				Where("id = ?", toNotebookID).
				UpdateColumn("note_count", gorm.Expr("note_count + 1")).Error
		}
		return nil
	})
}

// TrashTo 移入回收站（软删除），事务内扣减目录 note_count。
func (r *NoteRepo) TrashTo(ctx context.Context, n *model.Note) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&model.Note{}).
			Where("user_id = ? AND id = ?", n.UserID, n.ID).
			Updates(map[string]any{"deleted_at": gorm.Expr("NOW()"), "status": model.StatusTrash})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if n.NotebookID > 0 {
			return tx.Model(&model.Notebook{}).
				Where("id = ?", n.NotebookID).
				UpdateColumn("note_count", gorm.Expr("GREATEST(note_count - 1, 0)")).Error
		}
		return nil
	})
}

// RestoreTx 恢复笔记：若原目录已删除则回到未分类，事务内恢复 note_count。
func (r *NoteRepo) RestoreTx(ctx context.Context, n *model.Note, targetNotebookID uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Unscoped().Model(&model.Note{}).
			Where("id = ?", n.ID).
			Updates(map[string]any{"deleted_at": nil, "status": model.StatusNormal, "notebook_id": targetNotebookID})
		if res.Error != nil {
			return res.Error
		}
		if targetNotebookID > 0 {
			return tx.Model(&model.Notebook{}).
				Where("id = ?", targetNotebookID).
				UpdateColumn("note_count", gorm.Expr("note_count + 1")).Error
		}
		return nil
	})
}

// TrashNoteRow 回收站笔记行。
type TrashNoteRow struct {
	Type         string    `json:"type"` // 固定 "note"
	ID           uint64    `json:"id"`
	Title        string    `json:"title"`
	NotebookName string    `json:"notebook_name"`
	DeletedAt    time.Time `json:"deleted_at"`
}

// ListTrash 查询回收站笔记（分页在 service 层内存合并后处理）。
func (r *NoteRepo) ListTrash(ctx context.Context, userID uint64, keyword string) ([]TrashNoteRow, error) {
	q := r.db.WithContext(ctx).Unscoped().Model(&model.Note{}).
		Select("notes.id, notes.title, notes.deleted_at, " +
			"COALESCE(notebooks.name, '未分类') AS notebook_name").
		Joins("LEFT JOIN notebooks ON notebooks.id = notes.notebook_id").
		Where("notes.user_id = ? AND notes.deleted_at IS NOT NULL", userID)
	if keyword != "" {
		q = q.Where("notes.title LIKE ?", "%"+keyword+"%")
	}
	var list []TrashNoteRow
	err := q.Order("notes.deleted_at DESC").Scan(&list).Error
	return list, err
}

// ---- 供回收站/导出/导入使用的批量查询 ----

func (r *NoteRepo) ListByIDs(ctx context.Context, userID uint64, ids []uint64) ([]model.Note, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var list []model.Note
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND id IN ?", userID, ids).Find(&list).Error
	return list, err
}

func (r *NoteRepo) ListByNotebookIDs(ctx context.Context, userID uint64, notebookIDs []uint64) ([]model.Note, error) {
	var list []model.Note
	q := r.db.WithContext(ctx).Where("user_id = ?", userID)
	if len(notebookIDs) > 0 {
		q = q.Where("notebook_id IN ?", notebookIDs)
	}
	err := q.Order("notebook_id ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *NoteRepo) ListAll(ctx context.Context, userID uint64) ([]model.Note, error) {
	return r.ListByNotebookIDs(ctx, userID, nil)
}

// ListTitlesInNotebook 查询目录下已有标题（导入去重用）。
func (r *NoteRepo) ListTitlesInNotebook(ctx context.Context, userID, notebookID uint64) (map[string]bool, error) {
	var titles []string
	err := r.db.WithContext(ctx).Model(&model.Note{}).
		Where("user_id = ? AND notebook_id = ?", userID, notebookID).
		Pluck("title", &titles).Error
	set := make(map[string]bool, len(titles))
	for _, t := range titles {
		set[t] = true
	}
	return set, err
}

// ExistsByID 校验笔记存在且属于该用户。
func (r *NoteRepo) ExistsByID(ctx context.Context, userID, id uint64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.Note{}).
		Where("user_id = ? AND id = ?", userID, id).Count(&n).Error
	return n > 0, err
}

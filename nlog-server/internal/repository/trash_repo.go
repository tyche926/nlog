package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/tyche926/nlog/internal/model"
)

type TrashRepo struct{ db *gorm.DB }

func NewTrashRepo(db *gorm.DB) *TrashRepo { return &TrashRepo{db: db} }

// TrashNotebookRow 回收站目录行。
type TrashNotebookRow struct {
	Type       string    `json:"type"` // 固定 "notebook"
	ID         uint64    `json:"id"`
	Name       string    `json:"name"`
	ParentName string    `json:"parent_name"`
	DeletedAt  time.Time `json:"deleted_at"`
}

// ListTrashNotebooks 回收站中的目录列表。
func (r *TrashRepo) ListTrashNotebooks(ctx context.Context, userID uint64, keyword string) ([]TrashNotebookRow, error) {
	q := r.db.WithContext(ctx).Unscoped().Model(&model.Notebook{}).
		Select("notebooks.id, notebooks.name, notebooks.deleted_at, " +
			"COALESCE(p.name, '') AS parent_name").
		Joins("LEFT JOIN notebooks p ON p.id = notebooks.parent_id").
		Where("notebooks.user_id = ? AND notebooks.deleted_at IS NOT NULL", userID)
	if keyword != "" {
		q = q.Where("notebooks.name LIKE ?", "%"+keyword+"%")
	}
	var list []TrashNotebookRow
	err := q.Order("notebooks.deleted_at DESC").Scan(&list).Error
	return list, err
}

// GetTrashedByID 取回收站中的笔记（恢复/彻底删除前校验）。
func (r *TrashRepo) GetTrashedNote(ctx context.Context, userID, id uint64) (*model.Note, error) {
	var n model.Note
	err := r.db.WithContext(ctx).Unscoped().
		Where("user_id = ? AND id = ? AND deleted_at IS NOT NULL", userID, id).First(&n).Error
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *TrashRepo) GetTrashedNotebook(ctx context.Context, userID, id uint64) (*model.Notebook, error) {
	var nb model.Notebook
	err := r.db.WithContext(ctx).Unscoped().
		Where("user_id = ? AND id = ? AND deleted_at IS NOT NULL", userID, id).First(&nb).Error
	if err != nil {
		return nil, err
	}
	return &nb, nil
}

// RestoreNote 恢复笔记到指定目录（targetNotebookID=0 未分类），事务内维护计数。
func (r *TrashRepo) RestoreNote(ctx context.Context, n *model.Note, targetNotebookID uint64) error {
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

// RestoreNotebook 恢复目录到指定父目录（0=根级）。
func (r *TrashRepo) RestoreNotebook(ctx context.Context, userID, id, targetParentID uint64) error {
	return r.db.WithContext(ctx).Unscoped().Model(&model.Notebook{}).
		Where("user_id = ? AND id = ?", userID, id).
		Updates(map[string]any{"deleted_at": nil, "status": model.StatusNormal, "parent_id": targetParentID}).Error
}

// DeleteNotesForever 物理删除指定笔记（回收站内）。
func (r *TrashRepo) DeleteNotesForever(ctx context.Context, userID uint64, ids []uint64) (int64, error) {
	res := r.db.WithContext(ctx).Unscoped().
		Where("user_id = ? AND id IN ? AND deleted_at IS NOT NULL", userID, ids).
		Delete(&model.Note{})
	return res.RowsAffected, res.Error
}

// DeleteNotebooksForever 物理删除指定目录（回收站内）。
func (r *TrashRepo) DeleteNotebooksForever(ctx context.Context, userID uint64, ids []uint64) (int64, error) {
	res := r.db.WithContext(ctx).Unscoped().
		Where("user_id = ? AND id IN ? AND deleted_at IS NOT NULL", userID, ids).
		Delete(&model.Notebook{})
	return res.RowsAffected, res.Error
}

// EmptyTrash 一键清空当前用户回收站。
func (r *TrashRepo) EmptyTrash(ctx context.Context, userID uint64) (notes, notebooks int64, err error) {
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Unscoped().
			Where("user_id = ? AND deleted_at IS NOT NULL", userID).Delete(&model.Note{})
		if res.Error != nil {
			return res.Error
		}
		notes = res.RowsAffected
		res = tx.Unscoped().
			Where("user_id = ? AND deleted_at IS NOT NULL", userID).Delete(&model.Notebook{})
		if res.Error != nil {
			return res.Error
		}
		notebooks = res.RowsAffected
		return nil
	})
	return
}

// CleanupExpired 物理删除超过保留期的回收站数据（定时任务，30天）。
func (r *TrashRepo) CleanupExpired(ctx context.Context, before time.Time) (notes, notebooks int64, err error) {
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Unscoped().Where("deleted_at < ?", before).Delete(&model.Note{})
		if res.Error != nil {
			return res.Error
		}
		notes = res.RowsAffected
		res = tx.Unscoped().Where("deleted_at < ?", before).Delete(&model.Notebook{})
		if res.Error != nil {
			return res.Error
		}
		notebooks = res.RowsAffected
		return nil
	})
	return
}

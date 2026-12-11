package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/tyche926/nlog/internal/model"
)

type NotebookRepo struct{ db *gorm.DB }

func NewNotebookRepo(db *gorm.DB) *NotebookRepo { return &NotebookRepo{db: db} }

func (r *NotebookRepo) ListByUser(ctx context.Context, userID uint64) ([]model.Notebook, error) {
	var list []model.Notebook
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("sort_order ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *NotebookRepo) GetByID(ctx context.Context, userID, id uint64) (*model.Notebook, error) {
	var nb model.Notebook
	err := r.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&nb).Error
	if err != nil {
		return nil, err
	}
	return &nb, nil
}

// NameExistsSameParent 同父目录下是否已存在同名目录。
func (r *NotebookRepo) NameExistsSameParent(ctx context.Context, userID, parentID uint64, name string, excludeID uint64) (bool, error) {
	q := r.db.WithContext(ctx).Model(&model.Notebook{}).
		Where("user_id = ? AND parent_id = ? AND name = ?", userID, parentID, name)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var n int64
	err := q.Count(&n).Error
	return n > 0, err
}

func (r *NotebookRepo) Create(ctx context.Context, nb *model.Notebook) error {
	return r.db.WithContext(ctx).Create(nb).Error
}

func (r *NotebookRepo) Rename(ctx context.Context, userID, id uint64, name string) error {
	return r.db.WithContext(ctx).Model(&model.Notebook{}).
		Where("user_id = ? AND id = ?", userID, id).Update("name", name).Error
}

func (r *NotebookRepo) UpdateSort(ctx context.Context, userID, id uint64, sortOrder uint32, parentID uint64) error {
	return r.db.WithContext(ctx).Model(&model.Notebook{}).
		Where("user_id = ? AND id = ?", userID, id).
		Updates(map[string]any{"sort_order": sortOrder, "parent_id": parentID}).Error
}

// TrashTo 移入回收站（软删除），事务内将目录下笔记移入未分类。
// 目录不存在时返回 gorm.ErrRecordNotFound。
func (r *NotebookRepo) TrashTo(ctx context.Context, userID, id uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&model.Notebook{}).
			Where("user_id = ? AND id = ?", userID, id).
			Updates(map[string]any{"deleted_at": gorm.Expr("NOW()"), "status": model.StatusTrash})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		// 目录下的笔记移入未分类（notebook_id=0）
		return tx.Model(&model.Note{}).
			Where("user_id = ? AND notebook_id = ?", userID, id).
			Update("notebook_id", 0).Error
	})
}

// CountNotesIn 统计目录下的正常笔记数（移入回收站前提示用）。
func (r *NotebookRepo) CountNotesIn(ctx context.Context, userID, notebookID uint64) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.Note{}).
		Where("user_id = ? AND notebook_id = ?", userID, notebookID).Count(&n).Error
	return n, err
}

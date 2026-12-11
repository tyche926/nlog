package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/tyche926/nlog/internal/model"
)

type ExportRepo struct{ db *gorm.DB }

func NewExportRepo(db *gorm.DB) *ExportRepo { return &ExportRepo{db: db} }

func (r *ExportRepo) Create(ctx context.Context, t *model.ExportTask) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *ExportRepo) GetByTaskNo(ctx context.Context, userID uint64, taskNo string) (*model.ExportTask, error) {
	var t model.ExportTask
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND task_no = ?", userID, taskNo).First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *ExportRepo) UpdateStatus(ctx context.Context, taskNo, status string) error {
	return r.db.WithContext(ctx).Model(&model.ExportTask{}).
		Where("task_no = ?", taskNo).Update("status", status).Error
}

// UpdateProgress 增量更新已完成笔记数。
func (r *ExportRepo) UpdateProgress(ctx context.Context, taskNo string, completed int) error {
	return r.db.WithContext(ctx).Model(&model.ExportTask{}).
		Where("task_no = ?", taskNo).Update("completed_count", completed).Error
}

// Complete 任务完成：写入文件信息与过期时间。
func (r *ExportRepo) Complete(ctx context.Context, taskNo, fileName, filePath string, fileSize int64, expiresAt time.Time) error {
	return r.db.WithContext(ctx).Model(&model.ExportTask{}).
		Where("task_no = ?", taskNo).
		Updates(map[string]any{
			"status": "done", "file_name": fileName, "file_path": filePath,
			"file_size": fileSize, "completed_count": gorm.Expr("total_count"), "expires_at": expiresAt,
		}).Error
}

func (r *ExportRepo) Fail(ctx context.Context, taskNo, errMsg string) error {
	return r.db.WithContext(ctx).Model(&model.ExportTask{}).
		Where("task_no = ?", taskNo).
		Updates(map[string]any{"status": "failed", "error_msg": errMsg}).Error
}

func (r *ExportRepo) Delete(ctx context.Context, userID uint64, taskNo string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND task_no = ?", userID, taskNo).Delete(&model.ExportTask{}).Error
}

// ListExpired 查询已过期的任务（定时清理用）。
func (r *ExportRepo) ListExpired(ctx context.Context, before time.Time) ([]model.ExportTask, error) {
	var list []model.ExportTask
	err := r.db.WithContext(ctx).
		Where("expires_at IS NOT NULL AND expires_at < ?", before).Find(&list).Error
	return list, err
}

// DeleteBatch 批量删除任务记录（定时清理用）。
func (r *ExportRepo) DeleteBatch(ctx context.Context, ids []uint64) error {
	return r.db.WithContext(ctx).Where("id IN ?", ids).Delete(&model.ExportTask{}).Error
}

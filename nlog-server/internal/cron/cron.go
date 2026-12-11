// Package cron 定时任务：回收站 30 天清理（凌晨3点）、导出文件过期清理（凌晨4点）。
// 实现为每 30 分钟 tick + 按小时判断 + 每日去重，避免引入额外 cron 依赖。
package cron

import (
	"context"
	"log"
	"time"

	"github.com/tyche926/nlog/internal/repository"
)

type Jobs struct {
	trashRepo  *repository.TrashRepo
	exportRepo *repository.ExportRepo
	exportSvc  *RemoveExportFileService // 删除过期导出文件
}

// RemoveExportFileService 解耦 service 包：仅依赖删除文件行为。
type RemoveExportFileService struct {
	Remove func(path string)
}

func New(trashRepo *repository.TrashRepo, exportRepo *repository.ExportRepo, remover *RemoveExportFileService) *Jobs {
	return &Jobs{trashRepo: trashRepo, exportRepo: exportRepo, exportSvc: remover}
}

// Start 启动定时任务循环（阻塞前先在独立 goroutine 运行）。
func (j *Jobs) Start() {
	go j.loop()
}

func (j *Jobs) loop() {
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()
	lastTrashDay, lastExportDay := -1, -1
	for now := range ticker.C {
		hour := now.Hour()
		if hour == 3 && now.Day() != lastTrashDay {
			j.trashCleanup(now)
			lastTrashDay = now.Day()
		}
		if hour == 4 && now.Day() != lastExportDay {
			j.exportCleanup(now)
			lastExportDay = now.Day()
		}
	}
}

// trashCleanup 物理删除超过 30 天的回收站数据。
func (j *Jobs) trashCleanup(now time.Time) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	notes, notebooks, err := j.trashRepo.CleanupExpired(ctx, now.AddDate(0, 0, -30))
	if err != nil {
		log.Printf("[cron] trash cleanup failed: %v", err)
		return
	}
	log.Printf("[cron] trash cleanup done: notes=%d, notebooks=%d", notes, notebooks)
}

// exportCleanup 清理过期导出文件与任务记录。
func (j *Jobs) exportCleanup(now time.Time) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	tasks, err := j.exportRepo.ListExpired(ctx, now)
	if err != nil {
		log.Printf("[cron] export cleanup list failed: %v", err)
		return
	}
	if len(tasks) == 0 {
		return
	}
	ids := make([]uint64, 0, len(tasks))
	for _, t := range tasks {
		if j.exportSvc != nil && j.exportSvc.Remove != nil {
			j.exportSvc.Remove(t.FilePath)
		}
		ids = append(ids, t.ID)
	}
	if err := j.exportRepo.DeleteBatch(ctx, ids); err != nil {
		log.Printf("[cron] export cleanup delete records failed: %v", err)
		return
	}
	log.Printf("[cron] export cleanup done: %d tasks removed", len(ids))
}

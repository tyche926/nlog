// Package queue 异步任务队列（带缓冲 Channel + Worker Goroutine）。
// v0.1 无外部消息队列；IndexQueue 为知识库预留（worker 未启动，见开发日志）。
package queue

import (
	"context"
	"encoding/json"
	"log"

	"github.com/tyche926/nlog/internal/model"
	"github.com/tyche926/nlog/internal/repository"
	"github.com/tyche926/nlog/internal/service"
)

// ---- 知识库索引任务（v0.1 预留） ----

type IndexTask struct {
	NoteID  int64  `json:"note_id"`
	UserID  int64  `json:"user_id"`
	Action  string `json:"action"` // index | delete
	Content string `json:"content,omitempty"`
}

// IndexQueue 知识库索引任务队列，容量 1000。v0.1 仅声明，消费 worker 随向量库接入后启动。
var IndexQueue = make(chan IndexTask, 1000)

// ---- 导出任务 ----

// ExportQueue 导出任务队列，容量 100。
var ExportQueue = make(chan model.ExportTask, 100)

// StartExportWorkers 启动 n 个导出任务消费者。
func StartExportWorkers(n int, exportRepo *repository.ExportRepo, exportSvc *service.ExportService) {
	for i := 1; i <= n; i++ {
		go func(workerID int) {
			log.Printf("[export-worker] #%d started", workerID)
			for task := range ExportQueue {
				processExportTask(exportRepo, exportSvc, task)
			}
		}(i)
	}
}

func processExportTask(exportRepo *repository.ExportRepo, exportSvc *service.ExportService, task model.ExportTask) {
	ctx := context.Background()
	if err := exportRepo.UpdateStatus(ctx, task.TaskNo, "processing"); err != nil {
		log.Printf("[export-worker] task %s update status failed: %v", task.TaskNo, err)
		return
	}
	completed := 0
	err := exportSvc.ProcessTask(ctx, &task, func(done int) {
		completed = done
		_ = exportRepo.UpdateProgress(ctx, task.TaskNo, done)
	})
	if err != nil {
		log.Printf("[export-worker] task %s failed: %v", task.TaskNo, err)
		_ = exportRepo.Fail(ctx, task.TaskNo, err.Error())
		return
	}
	log.Printf("[export-worker] task %s done, format=%s, notes=%d", task.TaskNo, task.Format, completed)
}

// ParseNoteIDs 解析任务记录中的 note_ids JSON。
func ParseNoteIDs(raw string) []uint64 {
	if raw == "" {
		return nil
	}
	var ids []uint64
	_ = json.Unmarshal([]byte(raw), &ids)
	return ids
}

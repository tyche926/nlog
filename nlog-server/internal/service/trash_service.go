package service

import (
	"context"
	"sort"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/tyche926/nlog/internal/dto"
	"github.com/tyche926/nlog/internal/pkg/errcode"
	"github.com/tyche926/nlog/internal/repository"
)

const trashRetentionDays = 30

type TrashService struct {
	trashRepo  *repository.TrashRepo
	noteRepo   *repository.NoteRepo
	notebkRepo *repository.NotebookRepo
	rdb        *redis.Client
}

func NewTrashService(rdb *redis.Client, trashRepo *repository.TrashRepo, noteRepo *repository.NoteRepo, nbRepo *repository.NotebookRepo) *TrashService {
	return &TrashService{trashRepo: trashRepo, noteRepo: noteRepo, notebkRepo: nbRepo, rdb: rdb}
}

// invalidateNotebookTree 恢复操作会改变目录结构与 note_count，需失效目录树缓存。
func (s *TrashService) invalidateNotebookTree(ctx context.Context, userID uint64) {
	if s.rdb != nil {
		s.rdb.Del(ctx, notebookTreeCachePrefix+strconv.FormatUint(userID, 10))
	}
}

// TrashListItem 回收站条目（笔记+目录合并）。
type TrashListItem struct {
	Type          string    `json:"type"` // note / notebook
	ID            uint64    `json:"id"`
	Title         string    `json:"title"`          // 笔记标题或目录名
	NotebookName  string    `json:"notebook_name"`  // 笔记所属目录 / 目录的父目录名
	DeletedAt     time.Time `json:"deleted_at"`
	RemainingDays int       `json:"remaining_days"`
}

type TrashListResult struct {
	List       []TrashListItem `json:"list"`
	Pagination dto.Pagination  `json:"pagination"`
}

// List 回收站列表：笔记与目录合并按删除时间倒序，内存分页（数据量小，见开发日志）。
func (s *TrashService) List(ctx context.Context, userID uint64, typ, keyword string, page, pageSize int) (*TrashListResult, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 50 {
		pageSize = 50
	}

	items := make([]TrashListItem, 0)
	if typ == "" || typ == "note" {
		notes, err := s.noteRepo.ListTrash(ctx, userID, keyword)
		if err != nil {
			return nil, errcode.Internal("查询回收站失败: %v", err)
		}
		for _, n := range notes {
			items = append(items, TrashListItem{
				Type: "note", ID: n.ID, Title: n.Title,
				NotebookName: n.NotebookName, DeletedAt: n.DeletedAt,
				RemainingDays: remainingDays(n.DeletedAt),
			})
		}
	}
	if typ == "" || typ == "notebook" {
		nbs, err := s.trashRepo.ListTrashNotebooks(ctx, userID, keyword)
		if err != nil {
			return nil, errcode.Internal("查询回收站失败: %v", err)
		}
		for _, nb := range nbs {
			items = append(items, TrashListItem{
				Type: "notebook", ID: nb.ID, Title: nb.Name,
				NotebookName: nb.ParentName, DeletedAt: nb.DeletedAt,
				RemainingDays: remainingDays(nb.DeletedAt),
			})
		}
	}

	sort.Slice(items, func(i, j int) bool { return items[i].DeletedAt.After(items[j].DeletedAt) })

	total := int64(len(items))
	start := (page - 1) * pageSize
	if start > int(total) {
		start = int(total)
	}
	end := start + pageSize
	if end > int(total) {
		end = int(total)
	}
	result := &TrashListResult{List: items[start:end]}
	result.Pagination = dto.Pagination{Page: page, PageSize: pageSize, Total: total, TotalPages: (total + int64(pageSize) - 1) / int64(pageSize)}
	return result, nil
}

// Restore 批量恢复。
// 笔记：原目录已删除 → 回到未分类；目录：原父目录已删除 → 回到根级。
func (s *TrashService) Restore(ctx context.Context, userID uint64, items []dto.TrashItem) (restored, failed int, failedItems []map[string]any) {
	failedItems = []map[string]any{}
	for _, it := range items {
		var err error
		switch it.Type {
		case dto.TrashTypeNote:
			err = s.restoreNote(ctx, userID, it.ID)
		case dto.TrashTypeNotebook:
			err = s.restoreNotebook(ctx, userID, it.ID)
		}
		if err != nil {
			failed++
			failedItems = append(failedItems, map[string]any{"type": it.Type, "id": it.ID, "reason": err.Error()})
			continue
		}
		restored++
	}
	if restored > 0 {
		s.invalidateNotebookTree(ctx, userID)
	}
	return
}

func (s *TrashService) restoreNote(ctx context.Context, userID, id uint64) error {
	n, err := s.trashRepo.GetTrashedNote(ctx, userID, id)
	if err != nil {
		return errcode.NotFound("笔记不存在或不在回收站中")
	}
	target := uint64(0)
	if n.NotebookID > 0 {
		if nb, err := s.notebkRepo.GetByID(ctx, userID, n.NotebookID); err == nil {
			target = nb.ID // 原目录仍在
		}
	}
	if err := s.trashRepo.RestoreNote(ctx, n, target); err != nil {
		return errcode.Internal("恢复失败")
	}
	return nil
}

func (s *TrashService) restoreNotebook(ctx context.Context, userID, id uint64) error {
	nb, err := s.trashRepo.GetTrashedNotebook(ctx, userID, id)
	if err != nil {
		return errcode.NotFound("目录不存在或不在回收站中")
	}
	target := uint64(0)
	if nb.ParentID > 0 {
		if p, err := s.notebkRepo.GetByID(ctx, userID, nb.ParentID); err == nil {
			target = p.ID // 原父目录仍在
		}
	}
	if err := s.trashRepo.RestoreNotebook(ctx, userID, id, target); err != nil {
		return errcode.Internal("恢复失败")
	}
	return nil
}

// DeleteForever 批量彻底删除（物理删除）。
func (s *TrashService) DeleteForever(ctx context.Context, userID uint64, items []dto.TrashItem) (deleted int, err error) {
	noteIDs, nbIDs := splitItems(items)
	if len(noteIDs) > 0 {
		n, e := s.trashRepo.DeleteNotesForever(ctx, userID, noteIDs)
		if e != nil {
			return deleted, errcode.Internal("删除笔记失败: %v", e)
		}
		deleted += int(n)
	}
	if len(nbIDs) > 0 {
		n, e := s.trashRepo.DeleteNotebooksForever(ctx, userID, nbIDs)
		if e != nil {
			return deleted, errcode.Internal("删除目录失败: %v", e)
		}
		deleted += int(n)
	}
	return deleted, nil
}

// Empty 清空回收站。
func (s *TrashService) Empty(ctx context.Context, userID uint64) (notes, notebooks int64, err error) {
	notes, notebooks, err = s.trashRepo.EmptyTrash(ctx, userID)
	if err != nil {
		return 0, 0, errcode.Internal("清空回收站失败: %v", err)
	}
	return
}

func splitItems(items []dto.TrashItem) (noteIDs, nbIDs []uint64) {
	for _, it := range items {
		switch it.Type {
		case dto.TrashTypeNote:
			noteIDs = append(noteIDs, it.ID)
		case dto.TrashTypeNotebook:
			nbIDs = append(nbIDs, it.ID)
		}
	}
	return
}

// remainingDays 剩余保留天数（≥0）。
func remainingDays(deletedAt time.Time) int {
	elapsed := int(time.Since(deletedAt).Hours() / 24)
	days := trashRetentionDays - elapsed
	if days < 0 {
		return 0
	}
	return days
}

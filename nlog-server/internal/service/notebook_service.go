package service

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/tyche926/nlog/internal/model"
	"github.com/tyche926/nlog/internal/pkg/errcode"
	"github.com/tyche926/nlog/internal/repository"
)

const (
	notebookTreeCachePrefix = "notebook_tree:"
	notebookTreeCacheTTL    = 30 * time.Minute
)

type NotebookService struct {
	rdb  *redis.Client
	repo *repository.NotebookRepo
}

func NewNotebookService(rdb *redis.Client, repo *repository.NotebookRepo) *NotebookService {
	return &NotebookService{rdb: rdb, repo: repo}
}

// Tree 获取目录树。优先读 Redis 缓存（30 分钟），目录增删改时主动失效。
func (s *NotebookService) Tree(ctx context.Context, userID uint64) ([]*model.Notebook, error) {
	key := notebookTreeCachePrefix + strconv.FormatUint(userID, 10)
	if s.rdb != nil {
		if cached, err := s.rdb.Get(ctx, key).Bytes(); err == nil {
			var tree []*model.Notebook
			if err := json.Unmarshal(cached, &tree); err == nil && tree != nil {
				return tree, nil
			}
		}
		// 缓存未命中/损坏：回源 DB
	}

	list, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, errcode.Internal("查询目录失败: %v", err)
	}
	tree := buildNotebookTree(list)

	if s.rdb != nil {
		if data, err := json.Marshal(tree); err == nil {
			s.rdb.Set(ctx, key, data, notebookTreeCacheTTL)
		}
	}
	return tree, nil
}

// Create 创建目录（同父目录下重名校验）。
func (s *NotebookService) Create(ctx context.Context, userID uint64, name string, parentID uint64) (*model.Notebook, error) {
	if parentID > 0 {
		if _, err := s.repo.GetByID(ctx, userID, parentID); err != nil {
			return nil, errcode.BadRequest("父目录不存在")
		}
	}
	exists, err := s.repo.NameExistsSameParent(ctx, userID, parentID, name, 0)
	if err != nil {
		return nil, errcode.Internal("查询目录失败: %v", err)
	}
	if exists {
		return nil, errcode.BadRequest("该目录下已存在同名目录")
	}
	nb := &model.Notebook{UserID: userID, ParentID: parentID, Name: name}
	if err := s.repo.Create(ctx, nb); err != nil {
		return nil, errcode.Internal("创建目录失败: %v", err)
	}
	s.invalidateCache(ctx, userID)
	return nb, nil
}

// Rename 重命名目录。
func (s *NotebookService) Rename(ctx context.Context, userID, id uint64, name string) error {
	nb, err := s.repo.GetByID(ctx, userID, id)
	if err != nil {
		return errcode.NotFound("目录不存在")
	}
	exists, err := s.repo.NameExistsSameParent(ctx, userID, nb.ParentID, name, id)
	if err != nil {
		return errcode.Internal("查询目录失败: %v", err)
	}
	if exists {
		return errcode.BadRequest("该目录下已存在同名目录")
	}
	if err := s.repo.Rename(ctx, userID, id, name); err != nil {
		return errcode.Internal("重命名失败: %v", err)
	}
	s.invalidateCache(ctx, userID)
	return nil
}

// Sort 调整目录排序/拖拽换父目录。
func (s *NotebookService) Sort(ctx context.Context, userID, id uint64, sortOrder uint32, parentID uint64) error {
	if _, err := s.repo.GetByID(ctx, userID, id); err != nil {
		return errcode.NotFound("目录不存在")
	}
	if err := s.repo.UpdateSort(ctx, userID, id, sortOrder, parentID); err != nil {
		return errcode.Internal("排序失败: %v", err)
	}
	s.invalidateCache(ctx, userID)
	return nil
}

// Trash 目录移入回收站，返回移入未分类的笔记数。
func (s *NotebookService) Trash(ctx context.Context, userID, id uint64) (int64, error) {
	if _, err := s.repo.GetByID(ctx, userID, id); err != nil {
		return 0, errcode.NotFound("目录不存在")
	}
	moved, err := s.repo.CountNotesIn(ctx, userID, id)
	if err != nil {
		return 0, errcode.Internal("统计笔记数失败: %v", err)
	}
	if err := s.repo.TrashTo(ctx, userID, id); err != nil {
		return 0, errcode.Internal("移入回收站失败: %v", err)
	}
	s.invalidateCache(ctx, userID)
	return moved, nil
}

func (s *NotebookService) invalidateCache(ctx context.Context, userID uint64) {
	if s.rdb != nil {
		s.rdb.Del(ctx, notebookTreeCachePrefix+strconv.FormatUint(userID, 10))
	}
}

func buildNotebookTree(list []model.Notebook) []*model.Notebook {
	nodes := make(map[uint64]*model.Notebook, len(list))
	roots := make([]*model.Notebook, 0)
	for i := range list {
		nb := &list[i]
		nb.Children = []*model.Notebook{}
		nodes[nb.ID] = nb
	}
	for _, nb := range nodes {
		if parent, ok := nodes[nb.ParentID]; ok {
			parent.Children = append(parent.Children, nb)
		} else {
			// 根目录或父目录异常缺失时兜底挂到根级
			roots = append(roots, nb)
		}
	}
	return roots
}

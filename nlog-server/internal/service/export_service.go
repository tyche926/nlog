package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/tyche926/nlog/internal/config"
	"github.com/tyche926/nlog/internal/dto"
	"github.com/tyche926/nlog/internal/model"
	"github.com/tyche926/nlog/internal/pkg/errcode"
	"github.com/tyche926/nlog/internal/pkg/export"
	"github.com/tyche926/nlog/internal/repository"
)

type ExportService struct {
	cfg       *config.Config
	noteRepo  *repository.NoteRepo
	notebkRepo *repository.NotebookRepo
	exportRepo *repository.ExportRepo
}

func NewExportService(cfg *config.Config, noteRepo *repository.NoteRepo, nbRepo *repository.NotebookRepo, exportRepo *repository.ExportRepo) *ExportService {
	return &ExportService{cfg: cfg, noteRepo: noteRepo, notebkRepo: nbRepo, exportRepo: exportRepo}
}

// LoadNotesForScope 按 scope 解析待导出的笔记集合。
func (s *ExportService) LoadNotesForScope(ctx context.Context, userID uint64, scope string, noteIDs []uint64, notebookID uint64, includeChildren bool) ([]model.Note, error) {
	switch scope {
	case "selected":
		return s.noteRepo.ListByIDs(ctx, userID, noteIDs)
	case "notebook":
		ids := []uint64{notebookID}
		if includeChildren {
			ids = append(ids, s.descendantIDs(ctx, userID, notebookID)...)
		}
		return s.noteRepo.ListByNotebookIDs(ctx, userID, ids)
	default: // all
		return s.noteRepo.ListAll(ctx, userID)
	}
}

// descendantIDs 递归收集子目录 ID（一次性加载全量目录后在内存构建，量级小）。
func (s *ExportService) descendantIDs(ctx context.Context, userID, notebookID uint64) []uint64 {
	list, err := s.notebkRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil
	}
	children := map[uint64][]uint64{}
	for _, nb := range list {
		children[nb.ParentID] = append(children[nb.ParentID], nb.ID)
	}
	out := []uint64{}
	stack := []uint64{notebookID}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, cid := range children[cur] {
			out = append(out, cid)
			stack = append(stack, cid)
		}
	}
	return out
}

// CountForScope 预估待导出数量（同步/异步分流判断用）。
func (s *ExportService) CountForScope(ctx context.Context, userID uint64, req *dto.CreateExportTaskReq) (int, error) {
	notes, err := s.LoadNotesForScope(ctx, userID, req.Scope, req.NoteIDs, req.NotebookID, req.IncludeChildren)
	if err != nil {
		return 0, err
	}
	return len(notes), nil
}

// CreateTask 创建异步导出任务记录（入队由 controller 完成）。
func (s *ExportService) CreateTask(ctx context.Context, userID uint64, req *dto.CreateExportTaskReq, total int) (*model.ExportTask, error) {
	noteIDsJSON := ""
	if req.Scope == "selected" {
		b, _ := json.Marshal(req.NoteIDs)
		noteIDsJSON = string(b)
	}
	expiresAt := time.Now().Add(time.Duration(s.cfg.ExportExpireHours) * time.Hour)
	t := &model.ExportTask{
		TaskNo:     "exp_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16],
		UserID:     userID,
		Scope:      req.Scope,
		Format:     req.Format,
		NotebookID: req.NotebookID,
		NoteIDs:    noteIDsJSON,
		TotalCount: total,
		Status:     "pending",
		ExpiresAt:  &expiresAt,
	}
	if err := s.exportRepo.Create(ctx, t); err != nil {
		return nil, errcode.Internal("创建导出任务失败: %v", err)
	}
	return t, nil
}

// ProcessTask 执行异步导出任务（export worker 调用）。
// 返回处理过程中的进度回调（供 worker 更新 completed_count）。
func (s *ExportService) ProcessTask(ctx context.Context, task *model.ExportTask, setProgress func(done int)) error {
	var noteIDs []uint64
	if task.Scope == "selected" {
		_ = json.Unmarshal([]byte(task.NoteIDs), &noteIDs)
	}
	notes, err := s.LoadNotesForScope(ctx, task.UserID, task.Scope, noteIDs, task.NotebookID, true)
	if err != nil {
		return fmt.Errorf("加载笔记失败: %w", err)
	}
	if len(notes) == 0 {
		return fmt.Errorf("没有可导出的笔记")
	}

	// 目录路径映射：notebook_id → 相对路径（含父链）
	notebookPaths := s.notebookPathMap(ctx, task.UserID)

	var data []byte
	var fileName string
	now := time.Now()
	stamp := now.Format("20060102150405")

	switch task.Format {
	case "json":
		data, err = s.buildJSON(ctx, task.UserID, notes)
		fileName = fmt.Sprintf("notes_backup_%s.json", stamp)
	case "md", "html":
		entries, perr := s.buildZipEntries(ctx, notes, notebookPaths, task.Format, now)
		if perr != nil {
			err = perr
		} else {
			data, err = export.BuildZip(entries)
		}
		fileName = fmt.Sprintf("notes_backup_%s.zip", stamp)
	default:
		return fmt.Errorf("不支持的导出格式: %s", task.Format)
	}
	if err != nil {
		return fmt.Errorf("生成导出文件失败: %w", err)
	}

	filePath := filepath.Join(s.cfg.ExportDir, task.TaskNo+filepath.Ext(fileName))
	if err := export.WriteFile(filePath, data); err != nil {
		return fmt.Errorf("写入导出文件失败: %w", err)
	}
	setProgress(len(notes))
	return s.exportRepo.Complete(ctx, task.TaskNo, fileName, filePath, int64(len(data)), now.Add(time.Duration(s.cfg.ExportExpireHours)*time.Hour))
}

// notebookPathMap 构建 notebook_id → "父目录/子目录" 路径。
func (s *ExportService) notebookPathMap(ctx context.Context, userID uint64) map[uint64]string {
	list, err := s.notebkRepo.ListByUser(ctx, userID)
	paths := map[uint64]string{0: ""}
	if err != nil {
		return paths
	}
	byID := map[uint64]*model.Notebook{}
	for i := range list {
		byID[list[i].ID] = &list[i]
	}
	var resolve func(nb *model.Notebook) string
	resolve = func(nb *model.Notebook) string {
		if p, ok := paths[nb.ID]; ok {
			return p
		}
		var parentPath string
		if p, ok := byID[nb.ParentID]; ok && nb.ParentID != 0 {
			parentPath = resolve(p)
		}
		path := nb.Name
		if parentPath != "" {
			path = parentPath + "/" + nb.Name
		}
		paths[nb.ID] = path
		return path
	}
	for _, nb := range byID {
		resolve(nb)
	}
	return paths
}

// buildZipEntries 生成 zip 内条目：按目录路径分文件，md 原文 / html 包装。
func (s *ExportService) buildZipEntries(ctx context.Context, notes []model.Note, notebookPaths map[uint64]string, format string, now time.Time) ([]export.ZipEntry, error) {
	entries := make([]export.ZipEntry, 0, len(notes))
	used := map[string]bool{}
	for _, n := range notes {
		base := export.SanitizeFilename(n.Title)
		name := base
		for i := 1; used[notebookPaths[n.NotebookID]+"/"+name]; i++ {
			name = fmt.Sprintf("%s(%d)", base, i)
		}
		used[notebookPaths[n.NotebookID]+"/"+name] = true

		var content []byte
		if format == "html" {
			content = export.BuildHTML(n.Title, n.ContentHTML, now)
		} else {
			content = []byte(n.Content)
		}
		path := name + "." + format
		if p := notebookPaths[n.NotebookID]; p != "" {
			path = p + "/" + path
		}
		entries = append(entries, export.ZipEntry{Path: path, Content: content})
	}
	return entries, nil
}

// buildJSON 生成全量备份 JSON（目录树 + 笔记正文）。
func (s *ExportService) buildJSON(ctx context.Context, userID uint64, notes []model.Note) ([]byte, error) {
	nbs, err := s.notebkRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	backup := export.JSONBackup{
		ExportedAt: time.Now(),
		Version:    "v0.1",
		Notebooks:  make([]export.JSONNotebook, 0, len(nbs)),
		Notes:      make([]export.JSONNote, 0, len(notes)),
	}
	children := map[uint64][]uint64{}
	for _, nb := range nbs {
		backup.Notebooks = append(backup.Notebooks, export.JSONNotebook{
			ID: nb.ID, ParentID: nb.ParentID, Name: nb.Name,
			SortOrder: nb.SortOrder, NoteCount: nb.NoteCount,
		})
		children[nb.ParentID] = append(children[nb.ParentID], nb.ID)
	}
	for i := range backup.Notebooks {
		backup.Notebooks[i].Children = children[backup.Notebooks[i].ID]
	}
	for _, n := range notes {
		backup.Notes = append(backup.Notes, export.JSONNote{
			ID: n.ID, NotebookID: n.NotebookID, Title: n.Title,
			Content: n.Content, Summary: n.Summary, IsKnowledge: n.IsKnowledge,
			Version: n.Version, CreatedAt: n.CreatedAt, UpdatedAt: n.UpdatedAt,
		})
	}
	return json.MarshalIndent(backup, "", "  ")
}

// RemoveFile 删除导出文件（记录删除/任务清理时调用，文件不存在忽略）。
func (s *ExportService) RemoveFile(path string) {
	if path == "" {
		return
	}
	_ = os.Remove(path)
}

// GetTask 查询任务（校验属主）。
func (s *ExportService) GetTask(ctx context.Context, userID uint64, taskNo string) (*model.ExportTask, error) {
	t, err := s.exportRepo.GetByTaskNo(ctx, userID, taskNo)
	if err != nil {
		return nil, errcode.NotFound("导出任务不存在")
	}
	return t, nil
}

// ReadTaskFile 读取任务产物文件。
func (s *ExportService) ReadTaskFile(t *model.ExportTask) ([]byte, error) {
	if t.FilePath == "" {
		return nil, errcode.Internal("导出文件不存在")
	}
	return os.ReadFile(t.FilePath)
}

// DeleteTask 删除任务记录与文件。
func (s *ExportService) DeleteTask(t *model.ExportTask) error {
	s.RemoveFile(t.FilePath)
	if err := s.exportRepo.Delete(context.Background(), t.UserID, t.TaskNo); err != nil {
		return errcode.Internal("删除导出记录失败: %v", err)
	}
	return nil
}

// BuildSync 同步批量导出：≤阈值时内存打包（md/html → zip；json → 单文件）。
func (s *ExportService) BuildSync(ctx context.Context, userID uint64, notes []model.Note, format string) ([]byte, error) {
	if format == "json" {
		data, err := s.buildJSON(ctx, userID, notes)
		if err != nil {
			return nil, errcode.Internal("生成JSON失败: %v", err)
		}
		return data, nil
	}
	if format != "md" && format != "html" {
		return nil, errcode.BadRequest("不支持的导出格式，仅支持 md/html/json")
	}
	notebookPaths := s.notebookPathMap(ctx, userID)
	entries, err := s.buildZipEntries(ctx, notes, notebookPaths, format, time.Now())
	if err != nil {
		return nil, errcode.Internal("生成导出文件失败: %v", err)
	}
	data, err := export.BuildZip(entries)
	if err != nil {
		return nil, errcode.Internal("打包zip失败: %v", err)
	}
	return data, nil
}

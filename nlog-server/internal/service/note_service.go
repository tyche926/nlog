package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
	"github.com/redis/go-redis/v9"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
	"gorm.io/gorm"

	"github.com/tyche926/nlog/internal/model"
	"github.com/tyche926/nlog/internal/pkg/errcode"
	"github.com/tyche926/nlog/internal/repository"
)

const (
	noteDetailCachePrefix = "note:"
	noteDetailCacheTTL    = 10 * time.Minute

	importMaxFiles      = 100
	importMaxFileBytes  = 65535 // 与 notes.content TEXT 上限一致
	summaryRunes        = 100
	titleMaxRunes       = 200
)

var mdRenderer = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithRendererOptions(html.WithHardWraps()),
)

// bluePolicy 后端 HTML 白名单过滤（XSS 兜底，前端另有 DOMPurify）。
var bluePolicy = bluemonday.UGCPolicy()

type NoteService struct {
	rdb        *redis.Client
	noteRepo   *repository.NoteRepo
	notebkRepo *repository.NotebookRepo
}

func NewNoteService(rdb *redis.Client, noteRepo *repository.NoteRepo, nbRepo *repository.NotebookRepo) *NoteService {
	return &NoteService{rdb: rdb, noteRepo: noteRepo, notebkRepo: nbRepo}
}

// NoteListItem 列表行（不含正文）。
type NoteListItem = repository.NoteListRow

type NoteListResult struct {
	List       []NoteListItem `json:"list"`
	Pagination struct {
		Page       int   `json:"page"`
		PageSize   int   `json:"page_size"`
		Total      int64 `json:"total"`
		TotalPages int64 `json:"total_pages"`
	} `json:"pagination"`
}

// List 分页查询笔记列表。
func (s *NoteService) List(ctx context.Context, userID uint64, f repository.NoteListFilter) (*NoteListResult, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 10
	}
	if f.PageSize > 50 {
		f.PageSize = 50
	}
	rows, total, err := s.noteRepo.List(ctx, userID, f)
	if err != nil {
		return nil, errcode.Internal("查询笔记列表失败: %v", err)
	}
	result := &NoteListResult{List: rows}
	result.Pagination.Page = f.Page
	result.Pagination.PageSize = f.PageSize
	result.Pagination.Total = total
	result.Pagination.TotalPages = (total + int64(f.PageSize) - 1) / int64(f.PageSize)
	return result, nil
}

// NoteDetail 详情响应（含正文与目录名）。
type NoteDetail struct {
	model.Note
	NotebookName string `json:"notebook_name"`
}

// Detail 查询笔记详情（Redis 缓存 10 分钟）。
func (s *NoteService) Detail(ctx context.Context, userID, id uint64) (*NoteDetail, error) {
	key := noteDetailCachePrefix + uint64ToString(id)
	if s.rdb != nil {
		if cached, err := s.rdb.Get(ctx, key).Bytes(); err == nil {
			var d NoteDetail
			if err := json.Unmarshal(cached, &d); err == nil && d.UserID == userID {
				return &d, nil
			}
		}
	}

	n, err := s.noteRepo.GetByID(ctx, userID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errcode.NotFound("笔记不存在")
		}
		return nil, errcode.Internal("查询笔记失败: %v", err)
	}
	d := &NoteDetail{Note: *n, NotebookName: "未分类"}
	if n.NotebookID > 0 {
		if nb, err := s.notebkRepo.GetByID(ctx, userID, n.NotebookID); err == nil {
			d.NotebookName = nb.Name
		}
	}
	if s.rdb != nil {
		if data, err := json.Marshal(d); err == nil {
			s.rdb.Set(ctx, key, data, noteDetailCacheTTL)
		}
	}
	return d, nil
}

// Create 创建笔记：渲染 HTML + 摘要 + 事务维护目录计数。
func (s *NoteService) Create(ctx context.Context, userID uint64, title, content string, notebookID uint64, isKnowledge bool) (*model.Note, error) {
	if notebookID > 0 {
		if _, err := s.notebkRepo.GetByID(ctx, userID, notebookID); err != nil {
			return nil, errcode.BadRequest("目标目录不存在")
		}
	}
	html, summary := renderMarkdown(content)
	n := &model.Note{
		UserID:      userID,
		NotebookID:  notebookID,
		Title:       title,
		Content:     content,
		ContentHTML: html,
		Summary:     summary,
		IsKnowledge: isKnowledge,
		IndexStatus: "idle",
		Version:     1,
	}
	if err := s.noteRepo.Create(ctx, n); err != nil {
		return nil, errcode.Internal("创建笔记失败: %v", err)
	}
	if notebookID > 0 {
		s.invalidateNotebookTree(ctx, userID)
	}
	return n, nil
}

// Update 更新笔记（乐观锁），返回 409 表示版本冲突。
func (s *NoteService) Update(ctx context.Context, userID, id uint64, title, content string, notebookID uint64, isKnowledge bool, version int) (*model.Note, error) {
	old, err := s.noteRepo.GetByID(ctx, userID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errcode.NotFound("笔记不存在")
		}
		return nil, errcode.Internal("查询笔记失败: %v", err)
	}
	if notebookID > 0 && notebookID != old.NotebookID {
		if _, err := s.notebkRepo.GetByID(ctx, userID, notebookID); err != nil {
			return nil, errcode.BadRequest("目标目录不存在")
		}
	}
	html, summary := renderMarkdown(content)
	fields := map[string]any{
		"title":        title,
		"content":      content,
		"content_html": html,
		"summary":      summary,
		"notebook_id":  notebookID,
		"is_knowledge": isKnowledge,
	}
	if isKnowledge {
		fields["index_status"] = "idle" // v0.1 未接向量索引，重置状态（见开发日志）
	}
	affected, err := s.noteRepo.UpdateWithVersion(ctx, userID, id, version, fields)
	if err != nil {
		return nil, errcode.Internal("更新笔记失败: %v", err)
	}
	if affected == 0 {
		return nil, errcode.Conflict("笔记已被其他设备修改，请刷新后重试")
	}
	s.invalidateCache(ctx, id)
	if old.NotebookID != notebookID {
		s.invalidateNotebookTree(ctx, userID)
	}
	return s.noteRepo.GetByID(ctx, userID, id)
}

// Move 移动笔记到其他目录（事务维护计数）。
func (s *NoteService) Move(ctx context.Context, userID, id, toNotebookID uint64) error {
	n, err := s.noteRepo.GetByID(ctx, userID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errcode.NotFound("笔记不存在")
		}
		return errcode.Internal("查询笔记失败: %v", err)
	}
	if toNotebookID > 0 {
		if _, err := s.notebkRepo.GetByID(ctx, userID, toNotebookID); err != nil {
			return errcode.BadRequest("目标目录不存在")
		}
	}
	if err := s.noteRepo.MoveTx(ctx, userID, id, n.NotebookID, toNotebookID); err != nil {
		return errcode.Internal("移动失败: %v", err)
	}
	s.invalidateCache(ctx, id)
	s.invalidateNotebookTree(ctx, userID)
	return nil
}

// Trash 笔记移入回收站。
func (s *NoteService) Trash(ctx context.Context, userID, id uint64) error {
	n, err := s.noteRepo.GetByID(ctx, userID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errcode.NotFound("笔记不存在")
		}
		return errcode.Internal("查询笔记失败: %v", err)
	}
	if err := s.noteRepo.TrashTo(ctx, n); err != nil {
		return errcode.Internal("移入回收站失败: %v", err)
	}
	s.invalidateCache(ctx, id)
	s.invalidateNotebookTree(ctx, userID)
	return nil
}

// ---- Markdown 导入 ----

type ImportedFile struct {
	Title   string `json:"title"` // 用户重命名标题（可空，空则自动解析）
	Content []byte `json:"-"`     // 文件内容
	Name    string `json:"name"`  // 原始文件名
}

// ImportMaxFileBytes 暴露单文件大小上限给 controller（multipart 读取限量）。
func ImportMaxFileBytes() int { return importMaxFileBytes }

type ImportResult struct {
	Total        int              `json:"total"`
	SuccessCount int              `json:"success_count"`
	FailedCount  int              `json:"failed_count"`
	FailedItems  []ImportFailItem `json:"failed_items"`
}

type ImportFailItem struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// ImportMarkdown 批量导入 .md 文件。
// 标题优先级：用户重命名 > 正文首个一级标题 > 文件名；同目录重名自动追加 (n)。
func (s *NoteService) ImportMarkdown(ctx context.Context, userID, notebookID uint64, files []ImportedFile) (*ImportResult, error) {
	if len(files) == 0 {
		return nil, errcode.BadRequest("请选择要导入的 Markdown 文件")
	}
	if len(files) > importMaxFiles {
		return nil, errcode.BadRequest("单次最多导入%d个文件，请分批导入", importMaxFiles)
	}
	if notebookID > 0 {
		if _, err := s.notebkRepo.GetByID(ctx, userID, notebookID); err != nil {
			return nil, errcode.BadRequest("目标目录不存在")
		}
	}

	existingTitles, err := s.noteRepo.ListTitlesInNotebook(ctx, userID, notebookID)
	if err != nil {
		return nil, errcode.Internal("查询已有标题失败: %v", err)
	}

	result := &ImportResult{Total: len(files), FailedItems: []ImportFailItem{}}
	for _, f := range files {
		reason := validateMarkdownFile(f)
		if reason != "" {
			result.FailedCount++
			result.FailedItems = append(result.FailedItems, ImportFailItem{Name: f.Name, Reason: reason})
			continue
		}
		content := trimBOM(f.Content)
		if utf8.RuneCountInString(string(content)) == 0 {
			result.FailedCount++
			result.FailedItems = append(result.FailedItems, ImportFailItem{Name: f.Name, Reason: "内容为空，已跳过"})
			continue
		}
		title := firstNonEmpty(cleanTitle(f.Title), extractFirstH1(string(content)), fileNameToTitle(f.Name))
		title = dedupeTitle(title, existingTitles)
		if _, err := s.Create(ctx, userID, title, string(content), notebookID, false); err != nil {
			result.FailedCount++
			result.FailedItems = append(result.FailedItems, ImportFailItem{Name: f.Name, Reason: err.Error()})
			continue
		}
		existingTitles[title] = true
		result.SuccessCount++
	}
	return result, nil
}

func validateMarkdownFile(f ImportedFile) string {
	lower := strings.ToLower(f.Name)
	if !strings.HasSuffix(lower, ".md") && !strings.HasSuffix(lower, ".markdown") {
		return f.Name + " 不是 Markdown 文件"
	}
	if len(f.Content) > importMaxFileBytes {
		return f.Name + " 超过 64KB，无法导入"
	}
	trimmed := trimBOM(f.Content)
	if !utf8.Valid(trimmed) {
		return f.Name + " 编码不是 UTF-8，请转换后再导入"
	}
	return ""
}

// renderMarkdown 渲染 Markdown → (HTML, 摘要)。
func renderMarkdown(content string) (string, string) {
	var buf bytes.Buffer
	if content != "" {
		_ = mdRenderer.Convert([]byte(content), &buf)
	}
	html := bluePolicy.SanitizeBytes(buf.Bytes())
	return string(html), makeSummary(content)
}

// makeSummary 取纯文本前 100 字符作摘要。
func makeSummary(content string) string {
	plain := regexp.MustCompile(`(?m)^[#>\-\*\` + "`" + `]+|!\[.*?\]\(.*?\)|\[|\]|\n+`).ReplaceAllString(content, " ")
	plain = strings.Join(strings.Fields(plain), " ")
	runes := []rune(plain)
	if len(runes) > summaryRunes {
		return string(runes[:summaryRunes])
	}
	return plain
}

// extractFirstH1 提取正文首个一级标题（`# xxx`）。
func extractFirstH1(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return cleanTitle(strings.TrimPrefix(line, "# "))
		}
	}
	return ""
}

var illegalChars = regexp.MustCompile(`[\\/:*?"<>|]`)

// cleanTitle 清洗标题：去空白、非法字符替换为 _、截断 200 字符。
func cleanTitle(s string) string {
	s = illegalChars.ReplaceAllString(strings.TrimSpace(s), "_")
	if r := []rune(s); len(r) > titleMaxRunes {
		s = string(r[:titleMaxRunes])
	}
	return s
}

// fileNameToTitle 文件名 → 标题（去扩展名）。
func fileNameToTitle(name string) string {
	name = strings.TrimSuffix(name, ".md")
	name = strings.TrimSuffix(name, ".markdown")
	return cleanTitle(name)
}

// dedupeTitle 同目录重名追加 (1)/(2)…
func dedupeTitle(title string, existing map[string]bool) string {
	if title == "" {
		title = "未命名笔记"
	}
	if !existing[title] {
		return title
	}
	for i := 1; ; i++ {
		candidate := title + " (" + strconv.Itoa(i) + ")"
		if !existing[candidate] {
			return candidate
		}
	}
}

func trimBOM(b []byte) []byte {
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return b[3:]
	}
	return b
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

func (s *NoteService) invalidateCache(ctx context.Context, noteID uint64) {
	if s.rdb != nil {
		s.rdb.Del(ctx, noteDetailCachePrefix+uint64ToString(noteID))
	}
}

// invalidateNotebookTree 笔记增删/移动会改变目录的 note_count 冗余计数，
// 目录树缓存（notebook_tree:{uid}，30min）必须一并失效，否则 list_notebooks 返回旧计数。
func (s *NoteService) invalidateNotebookTree(ctx context.Context, userID uint64) {
	if s.rdb != nil {
		s.rdb.Del(ctx, notebookTreeCachePrefix+strconv.FormatUint(userID, 10))
	}
}

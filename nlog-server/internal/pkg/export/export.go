// Package export 导出文件纯生成逻辑：HTML 模板、zip 打包、JSON 备份、文件名清洗。
// PDF 渲染已注释停用（见 pdf.go）。
// 不依赖数据库，方便单测。
package export

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// HTMLTemplate 单篇/批量 HTML 导出的完整文档模板。
const HTMLTemplate = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>%s</title>
<style>
body{max-width:820px;margin:40px auto;padding:0 20px;font-family:-apple-system,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;line-height:1.7;color:#24292f}
h1{border-bottom:1px solid #d0d7de;padding-bottom:8px}
pre{background:#f6f8fa;padding:12px;border-radius:6px;overflow:auto}
code{background:#f6f8fa;padding:2px 4px;border-radius:4px}
pre code{background:none;padding:0}
blockquote{border-left:4px solid #d0d7de;margin:0;padding-left:16px;color:#57606a}
table{border-collapse:collapse}td,th{border:1px solid #d0d7de;padding:6px 12px}
.meta{color:#8b949e;font-size:13px;margin-bottom:24px}
</style>
</head>
<body>
<h1>%s</h1>
<div class="meta">导出时间：%s</div>
%s
</body>
</html>
`

// BuildHTML 生成单篇完整 HTML 文档。
func BuildHTML(title, contentHTML string, exportedAt time.Time) []byte {
	return []byte(fmt.Sprintf(HTMLTemplate, title, title,
		exportedAt.Format("2006-01-02 15:04:05"), contentHTML))
}

// ZipEntry zip 包内一个文件条目，Path 为相对路径（含目录）。
type ZipEntry struct {
	Path    string
	Content []byte
}

// BuildZip 打包 zip 到内存。
func BuildZip(entries []ZipEntry) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		w, err := zw.Create(e.Path)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(e.Content); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// WriteFile 原子写文件（先写临时文件再重命名）。
func WriteFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// JSONBackup 批量导出 JSON 备份结构。
type JSONBackup struct {
	ExportedAt time.Time        `json:"exported_at"`
	Version    string           `json:"version"`
	Notebooks  []JSONNotebook   `json:"notebooks"`
	Notes      []JSONNote       `json:"notes"`
}

type JSONNotebook struct {
	ID        uint64   `json:"id"`
	ParentID  uint64   `json:"parent_id"`
	Name      string   `json:"name"`
	SortOrder uint32   `json:"sort_order"`
	NoteCount uint32   `json:"note_count"`
	Children  []uint64 `json:"children"`
}

type JSONNote struct {
	ID          uint64    `json:"id"`
	NotebookID  uint64    `json:"notebook_id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	Summary     string    `json:"summary"`
	IsKnowledge bool      `json:"is_knowledge"`
	Version     int       `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

var illegalNameChars = regexp.MustCompile(`[\\/:*?"<>|\r\n]`)

// SanitizeFilename 清洗文件/目录名中的非法字符，空结果回退为 "untitled"。
func SanitizeFilename(name string) string {
	name = illegalNameChars.ReplaceAllString(strings.TrimSpace(name), "_")
	if name == "" || name == "." || name == ".." {
		return "untitled"
	}
	if len(name) > 80 { // 防止超长文件名
		name = string([]rune(name)[:80])
	}
	return name
}

// PDF 导出功能已注释停用（裁剪镜像 Chromium 依赖），恢复方式见 pdf.go 顶部说明。
// import ("context"; "os/exec") 与 RenderPDF/chromeLookupPath 一并注释。

// // RenderPDF 使用无头 Chrome 将 HTML 渲染为 PDF（chromedp）。
// // Chrome 未安装时返回可读错误。
// func RenderPDF(ctx context.Context, htmlContent []byte, outPath string, chromeBin string) error {
// 	if _, err := exec.LookPath(chromeLookupPath(chromeBin)); err != nil {
// 		return fmt.Errorf("PDF 导出需要服务器安装 Chromium/Chrome（未找到可执行文件）")
// 	}
// 	return renderPDFWithChromedp(ctx, htmlContent, outPath, chromeBin)
// }
//
// func chromeLookupPath(chromeBin string) string {
// 	if chromeBin != "" {
// 		return chromeBin
// 	}
// 	return "chromium"
// }

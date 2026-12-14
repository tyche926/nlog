//go:build ignore

// PDF 导出功能已注释停用（为裁剪镜像中的 Chromium 依赖，减小镜像体积约 650MB）。
// 如需恢复：删除下方 build tag、恢复 export.go 中 RenderPDF、
// 恢复 export_controller.go 中 case "pdf" 分支，并在 Dockerfile.backend 中重新安装 chromium。
package export

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/chromedp/chromedp"
)

const pdfTimeout = 60 * time.Second

// renderPDFWithChromedp 无头浏览器渲染 HTML → PDF。
// chromedp 依赖集中在本文件；如需裁剪 PDF 功能仅需删除本文件并移除依赖。
func renderPDFWithChromedp(ctx context.Context, htmlContent []byte, outPath, chromeBin string) error {
	// 写入临时 HTML，通过 file:// 协议加载（避免 data: URL 长度限制）
	tmpHTML, err := os.CreateTemp("", "nlog-export-*.html")
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %w", err)
	}
	tmpPath := tmpHTML.Name()
	defer os.Remove(tmpPath)
	if _, err := tmpHTML.Write(htmlContent); err != nil {
		tmpHTML.Close()
		return err
	}
	tmpHTML.Close()

	execAllocOpts := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	if chromeBin != "" {
		execAllocOpts = append(execAllocOpts, chromedp.ExecPath(chromeBin))
	}
	execAllocOpts = append(execAllocOpts,
		chromedp.Flag("no-sandbox", true), // 容器环境兼容
		chromedp.Flag("disable-gpu", true),
	)

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, execAllocOpts...)
	defer cancelAlloc()
	browserCtx, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()
	browserCtx, cancelTimeout := context.WithTimeout(browserCtx, pdfTimeout)
	defer cancelTimeout()

	// chromedp v0.24+ 泛型 API：Do 组合 Void 动作，Run[T] 获取结果
	if err := chromedp.Do(browserCtx,
		chromedp.Navigate("file://"+filepath.ToSlash(tmpPath)),
		chromedp.WaitReady("body"),
	); err != nil {
		return fmt.Errorf("PDF 页面加载失败: %w", err)
	}
	pdfBuf, err := chromedp.Run(browserCtx, chromedp.PrintToPDF())
	if err != nil {
		return fmt.Errorf("PDF 渲染失败: %w", err)
	}
	if len(bytes.TrimSpace(pdfBuf)) == 0 {
		return fmt.Errorf("PDF 渲染结果为空")
	}
	return os.WriteFile(outPath, pdfBuf, 0o644)
}

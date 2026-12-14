// Package version —— 版本信息的唯一来源（单一事实源）
//
// 编译产物（二进制 / Docker 镜像）的版本号以此处的 Version 常量为准：
//   - Makefile 从本文件提取 Version 作为 go build 产物与 docker 镜像 tag，
//     保证「编译版本 = 代码版本」
//   - GitCommit / BuildTime 在构建时通过 -ldflags -X 注入，默认 unknown
package version

// Version 当前服务版本号，发版时仅修改此处
const Version = "1.0.0"

// GitCommit / BuildTime 构建信息（由 ldflags 注入，见 Makefile / Dockerfile）
var (
	GitCommit = "unknown"
	BuildTime = "unknown"
)

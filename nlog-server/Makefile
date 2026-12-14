# nlog-server Makefile —— 后端本地构建 + Docker 镜像构建（Ubuntu/Linux 使用）
# 版本号唯一来源：internal/pkg/version/version.go 的 Version 常量
# 编译产物（二进制 / Docker 镜像 tag / /health 接口返回）与代码版本保持一致
# 常用命令：make help

# ---- 版本：从代码中提取，单一事实源 ----
VERSION     := $(shell sed -n 's/^const Version = "\(.*\)"/\1/p' internal/pkg/version/version.go)
GIT_COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_TIME  := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')

IMAGE_NAME ?= nlog-backend
# 镜像 tag 默认取代码版本，可覆盖：make docker-build TAG=dev
TAG        ?= $(VERSION)
# 可选镜像仓库前缀，如 docker.io/tyche926 或 registry.cn-hangzhou.aliyuncs.com/your-ns
# 用法：make docker-build REGISTRY=docker.io/tyche926
REGISTRY   ?=
DOCKERFILE ?= Dockerfile.backend

ifneq ($(REGISTRY),)
FULL_IMAGE := $(REGISTRY)/$(IMAGE_NAME):$(TAG)
else
FULL_IMAGE := $(IMAGE_NAME):$(TAG)
endif

LDFLAGS := -s -w \
	-X 'github.com/tyche926/nlog/internal/pkg/version.GitCommit=$(GIT_COMMIT)' \
	-X 'github.com/tyche926/nlog/internal/pkg/version.BuildTime=$(BUILD_TIME)'

.PHONY: help version build vet tidy docker-build docker-push compose-up compose-down compose-logs clean

help: ## 显示帮助
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

version: ## 显示从代码中提取的版本信息
	@echo "Version:    $(VERSION)"
	@echo "GitCommit:  $(GIT_COMMIT)"
	@echo "BuildTime:  $(BUILD_TIME)"

build: ## 本地编译（版本号注入二进制），产物 bin/server；交叉编译：GOOS=linux GOARCH=amd64 make build
	CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o bin/server ./cmd/server
	@echo "构建完成：bin/server (v$(VERSION))"

vet: ## 静态检查
	go vet ./...

tidy: ## 整理 go.mod
	go mod tidy

docker-build: ## 构建 Docker 镜像：nlog-backend:$(VERSION)，同时打 latest 标签（容器内编译，无需本地 Go）
	docker build -f $(DOCKERFILE) \
		--build-arg GIT_COMMIT=$(GIT_COMMIT) \
		--build-arg BUILD_TIME=$(BUILD_TIME) \
		-t $(FULL_IMAGE) \
		-t $(if $(REGISTRY),$(REGISTRY)/$(IMAGE_NAME),$(IMAGE_NAME)):latest .
	@echo "镜像构建完成：$(FULL_IMAGE)（代码版本 v$(VERSION)）"

docker-push: ## 推送镜像到仓库（需先 docker login）
	docker push $(FULL_IMAGE)
	docker push $(if $(REGISTRY),$(REGISTRY)/$(IMAGE_NAME),$(IMAGE_NAME)):latest

compose-up: ## 启动本地依赖栈（mysql+redis+backend，需先 cp .env.example .env）
	docker compose up -d --build

compose-down: ## 停止本地依赖栈
	docker compose down

compose-logs: ## 跟踪 backend 日志
	docker compose logs -f backend

clean: ## 清理构建产物
	rm -rf bin

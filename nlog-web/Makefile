# nlog-web Makefile —— 前端本地构建 + Docker 镜像构建（Ubuntu/Linux 使用）
# 版本号唯一来源：package.json 的 version 字段（构建时注入 __APP_VERSION__，页面展示）
# 常用命令：make help

# ---- 版本：从 package.json 提取，单一事实源 ----
VERSION := $(shell node -p "require('./package.json').version")

IMAGE_NAME ?= nlog-web
# 镜像 tag 默认取 package.json 版本，可覆盖：make docker-build TAG=dev
TAG        ?= $(VERSION)
# 可选镜像仓库前缀，如 docker.io/tyche926
REGISTRY   ?=

ifneq ($(REGISTRY),)
FULL_IMAGE := $(REGISTRY)/$(IMAGE_NAME):$(TAG)
else
FULL_IMAGE := $(IMAGE_NAME):$(TAG)
endif

.PHONY: help version install dev build docker-build docker-push clean

help: ## 显示帮助
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

version: ## 显示从 package.json 提取的版本
	@echo "Version: $(VERSION)"

install: ## 安装依赖
	npm ci --no-audit --no-fund

dev: ## 本地开发（需后端运行在 8080，vite 代理 /api）
	npm run dev

build: ## 本地类型检查 + 构建（产物 dist/）
	npm run build
	@echo "构建完成：dist/ (v$(VERSION))"

docker-build: ## 构建 Docker 镜像：nlog-web:$(VERSION)，同时打 latest 标签
	docker build -t $(FULL_IMAGE) \
		-t $(if $(REGISTRY),$(REGISTRY)/$(IMAGE_NAME),$(IMAGE_NAME)):latest .
	@echo "镜像构建完成：$(FULL_IMAGE)（代码版本 v$(VERSION)）"

docker-push: ## 推送镜像到仓库（需先 docker login）
	docker push $(FULL_IMAGE)
	docker push $(if $(REGISTRY),$(REGISTRY)/$(IMAGE_NAME),$(IMAGE_NAME)):latest

clean: ## 清理构建产物
	rm -rf dist

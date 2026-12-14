# nlog-web Makefile —— 前端本地构建 + Docker 镜像构建（Ubuntu/Linux 使用）
# 常用命令：make help

IMAGE_NAME ?= nlog-web
TAG        ?= latest
# 可选镜像仓库前缀，如 docker.io/tyche926
REGISTRY   ?=

ifneq ($(REGISTRY),)
FULL_IMAGE := $(REGISTRY)/$(IMAGE_NAME):$(TAG)
else
FULL_IMAGE := $(IMAGE_NAME):$(TAG)
endif

.PHONY: help install dev build docker-build docker-push clean

help: ## 显示帮助
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

install: ## 安装依赖
	npm ci --no-audit --no-fund

dev: ## 本地开发（需后端运行在 8080，vite 代理 /api）
	npm run dev

build: ## 本地类型检查 + 构建（产物 dist/）
	npm run build

docker-build: ## 构建 Docker 镜像（Node 多阶段构建，无需本地 Node）
	docker build -t $(FULL_IMAGE) .
	@echo "镜像构建完成：$(FULL_IMAGE)"

docker-push: ## 推送镜像到仓库（需先 docker login）
	docker push $(FULL_IMAGE)

clean: ## 清理构建产物
	rm -rf dist

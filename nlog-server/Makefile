# nlog-server Makefile —— 后端本地构建 + Docker 镜像构建（Ubuntu/Linux 使用）
# 常用命令：make help

IMAGE_NAME ?= nlog-backend
TAG        ?= latest
# 可选镜像仓库前缀，如 docker.io/tyche926 或 registry.cn-hangzhou.aliyuncs.com/your-ns
# 用法：make docker-build REGISTRY=docker.io/tyche926 TAG=v0.1
REGISTRY   ?=
DOCKERFILE ?= Dockerfile.backend

ifneq ($(REGISTRY),)
FULL_IMAGE := $(REGISTRY)/$(IMAGE_NAME):$(TAG)
else
FULL_IMAGE := $(IMAGE_NAME):$(TAG)
endif

.PHONY: help build vet tidy docker-build docker-push compose-up compose-down compose-logs clean

help: ## 显示帮助
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

build: ## 本地编译二进制到 bin/server（交叉用：GOOS=linux GOARCH=amd64 make build）
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/server ./cmd/server

vet: ## 静态检查
	go vet ./...

tidy: ## 整理 go.mod
	go mod tidy

docker-build: ## 构建 Docker 镜像（多阶段，容器内编译，无需本地 Go）
	docker build -f $(DOCKERFILE) -t $(FULL_IMAGE) .
	@echo "镜像构建完成：$(FULL_IMAGE)"

docker-push: ## 推送镜像到仓库（需先 docker login）
	docker push $(FULL_IMAGE)

compose-up: ## 启动本地依赖栈（mysql+redis+backend，需先 cp .env.example .env）
	docker compose up -d --build

compose-down: ## 停止本地依赖栈
	docker compose down

compose-logs: ## 跟踪 backend 日志
	docker compose logs -f backend

clean: ## 清理构建产物
	rm -rf bin

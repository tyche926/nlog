# 仓库根 Makefile —— 一键构建/启动整栈镜像（Ubuntu/Linux 使用）
# 也可以直接使用 deploy/quick-start.sh
# 常用命令：make help

COMPOSE_FILE := deploy/docker-compose.prod.yml
ENV_FILE     := deploy/.env
BACKEND_DIR  := nlog-server
WEB_DIR      := nlog-web

.PHONY: help build-images push-images up down restart logs health clean

help: ## 显示帮助
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

build-images: ## 构建前后端 Docker 镜像（nlog-backend / nlog-web）
	docker build -t nlog-backend:latest $(BACKEND_DIR)
	docker build -t nlog-web:latest $(WEB_DIR)
	@echo "镜像构建完成：nlog-backend:latest / nlog-web:latest"

push-images: ## 推送镜像（需先 docker login，并在 deploy/.env 配置仓库地址）
	docker push $$(grep -E '^BACKEND_IMAGE=' $(ENV_FILE) | cut -d= -f2)
	docker push $$(grep -E '^WEB_IMAGE=' $(ENV_FILE) | cut -d= -f2)

up: ## 启动整栈（需先构建镜像；首次运行建议用 deploy/quick-start.sh）
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) up -d

down: ## 停止整栈
	docker compose -f $(COMPOSE_FILE) down

restart: ## 重启整栈
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) restart

logs: ## 跟踪后端日志
	docker compose -f $(COMPOSE_FILE) logs -f backend

health: ## 检查后端健康状态
	curl -s http://localhost:8080/api/v1/health && echo

clean: ## 停止并删除容器（数据卷保留；加 V=1 连数据卷一起删）
	docker compose -f $(COMPOSE_FILE) down
ifeq ($(V),1)
	docker volume rm nlog_mysql_data nlog_redis_data nlog_export_data 2>/dev/null || true
endif

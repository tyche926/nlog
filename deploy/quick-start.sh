#!/usr/bin/env bash
# quick-start.sh —— nlog 整栈快速启动（Ubuntu/Docker 环境）
# 用法：
#   cd deploy && ./quick-start.sh          # 构建（如镜像不存在）+ 启动整栈
#   ./quick-start.sh --force-build         # 强制重新构建前后端镜像
set -euo pipefail

cd "$(dirname "$0")"
ROOT_DIR="$(cd .. && pwd)"

FORCE_BUILD=false
[[ "${1:-}" == "--force-build" ]] && FORCE_BUILD=true

echo "==> [1/5] 检查 Docker 环境"
command -v docker >/dev/null || { echo "错误：未安装 docker"; exit 1; }
docker compose version >/dev/null 2>&1 || { echo "错误：未安装 docker compose 插件"; exit 1; }

echo "==> [2/5] 准备环境变量（deploy/.env）"
if [[ ! -f .env ]]; then
  cp .env.example .env
  # 生成随机 JWT_SECRET，避免使用示例默认值
  if command -v openssl >/dev/null; then
    JWT_SECRET_VALUE="$(openssl rand -hex 32)"
    sed -i "s|^JWT_SECRET=.*|JWT_SECRET=${JWT_SECRET_VALUE}|" .env
  fi
  echo "已生成 deploy/.env（JWT_SECRET 已随机化，密码为示例值，建议修改）"
else
  echo "deploy/.env 已存在，跳过"
fi

echo "==> [3/5] 构建镜像"
if $FORCE_BUILD || ! docker image inspect nlog-backend:latest >/dev/null 2>&1; then
  echo "---- 构建 nlog-backend ----"
  docker build -t nlog-backend:latest "$ROOT_DIR/nlog-server"
else
  echo "nlog-backend:latest 已存在，跳过（--force-build 可强制重建）"
fi
if $FORCE_BUILD || ! docker image inspect nlog-web:latest >/dev/null 2>&1; then
  echo "---- 构建 nlog-web ----"
  docker build -t nlog-web:latest "$ROOT_DIR/nlog-web"
else
  echo "nlog-web:latest 已存在，跳过（--force-build 可强制重建）"
fi

echo "==> [4/5] 启动整栈（mysql + redis + backend + web）"
docker compose -f docker-compose.prod.yml --env-file .env up -d

echo "==> [5/5] 等待后端就绪"
WEB_PORT="$(grep -E '^WEB_PORT=' .env | cut -d= -f2 || true)"
WEB_PORT="${WEB_PORT:-80}"
for i in $(seq 1 30); do
  if curl -sf "http://localhost:${WEB_PORT}/api/v1/health" >/dev/null 2>&1; then
    echo ""
    echo "=============================================="
    echo " nlog 启动完成！"
    echo " 前端地址：  http://localhost:${WEB_PORT}"
    echo " 后端直连：  http://localhost:8080/api/v1/health"
    echo " 查看日志：  docker compose -f deploy/docker-compose.prod.yml logs -f backend"
    echo "=============================================="
    exit 0
  fi
  printf "."
  sleep 2
done

echo ""
echo "警告：后端健康检查超时，请排查日志："
echo "  docker compose -f deploy/docker-compose.prod.yml logs backend"
exit 1

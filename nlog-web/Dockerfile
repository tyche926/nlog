# nlog-web Dockerfile —— 前端多阶段构建：Node 构建 + Nginx 托管
# 说明：
# - 生产环境 API 通过 Nginx 反向代理 /api → 后端容器，前端代码默认请求相对路径 /api/v1
# - 后端地址通过环境变量 BACKEND_UPSTREAM 注入（官方 nginx 镜像的 templates + envsubst 机制）

# =================== Stage 1: Build ===================
FROM node:20-alpine AS builder

WORKDIR /app

# 先复制依赖清单，利用层缓存
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund

COPY . .

# 前端 API 基础路径：走同域反代时保持默认 /api/v1 即可
ARG VITE_API_BASE_URL=/api/v1
ENV VITE_API_BASE_URL=$VITE_API_BASE_URL

RUN npm run build

# =================== Stage 2: Runtime ===================
FROM nginx:1.27-alpine

COPY --from=builder /app/dist /usr/share/nginx/html

# nginx 配置模板（BACKEND_UPSTREAM 由 envsubst 渲染到 /etc/nginx/conf.d/default.conf）
COPY nginx/templates/ /etc/nginx/templates/

ENV BACKEND_UPSTREAM=http://backend:8080
ENV TZ=Asia/Shanghai

EXPOSE 80

HEALTHCHECK --interval=30s --timeout=5s --retries=3 \
    CMD wget -qO /dev/null http://localhost/ || exit 1

CMD ["nginx", "-g", "daemon off;"]

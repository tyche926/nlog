# nlog MCP 服务产品开发文档

---

## 1. 产品概述

### 1.1 业务目标

将 nlog 笔记平台的 AI 知识库功能封装为标准的 **Model Context Protocol (MCP)** 服务，使 AI 助手（Claude Desktop、Cursor、Cline 等）能够：

- 通过语义搜索检索用户的 Markdown 笔记
- 基于用户知识库进行 RAG 增强问答
- 获取用户笔记列表与详情
- 查看知识库统计信息

**核心价值**：让用户的个人笔记成为 AI 助手的"长期记忆"，AI 回答问题时自动引用用户积累的知识。

### 1.2 MCP 协议简介

MCP（Model Context Protocol）是由 Anthropic 发布的开源协议，定义了 AI 模型与外部工具/数据源之间的标准通信方式。MCP 服务支持三种交互原语：

| 原语 | 用途 | nlog MCP 中的体现 |
|------|------|------------------|
| **Tools** | 可调用的函数，AI 可主动调用 | `semantic_search`、`rag_ask`、`list_notes` |
| **Resources** | 可读取的数据，AI 按需访问 | `note:///{id}` 获取笔记内容 |
| **Prompts** | 预定义的提示词模板 | `kb_qa`（知识库问答模板） |

### 1.3 整体架构图

```
┌──────────────────────────────────────────────────────────────┐
│                    AI Client（Claude / Cursor）                │
│                     通过 MCP 协议连接                          │
└───────────────────────────┬──────────────────────────────────┘
                            │  stdio / SSE / HTTP
                            ▼
┌──────────────────────────────────────────────────────────────┐
│                    nlog-mcp-server                            │
│  ┌─────────────┐  ┌──────────────┐  ┌─────────────────────┐  │
│  │ Tool Handler │  │Resource Handler│  │  Prompt Handler    │  │
│  │ · search     │  │ · note:///id  │  │  · kb_qa template  │  │
│  │ · ask        │  │ · knowledge://│  │                     │  │
│  │ · list       │  │   stats       │  │                     │  │
│  └──────┬───────┘  └──────┬───────┘  └──────────┬──────────┘  │
│         │                 │                       │             │
│         └─────────┬───────┴───────────────────────┘             │
│                   ▼                                             │
│         ┌─────────────────┐                                    │
│         │  APIClient (HTTP)│                                    │
│         │  · Bearer JWT    │                                    │
│         │  · X-API-Key     │                                    │
│         └────────┬────────┘                                    │
└──────────────────┼──────────────────────────────────────────────┘
                   │  HTTP REST
                   ▼
┌──────────────────────────────────────────────────────────────┐
│                    nlog-backend (Go + Gin)                     │
│  POST /api/v1/knowledge/search    ← 语义搜索                   │
│  POST /api/v1/knowledge/ask       ← RAG 问答上下文              │
│  GET  /api/v1/notes               ← 笔记列表                   │
│  GET  /api/v1/notes/:id           ← 笔记详情                   │
│  GET  /api/v1/knowledge/stats     ← 知识库统计                  │
└──────────────────────────────────────────────────────────────┘
```

---

## 2. MCP Server 设计

### 2.1 技术选型

| 技术 | 选型理由 |
|------|---------|
| **TypeScript / Node.js** | MCP 官方 SDK 仅提供 TypeScript/Python，生态最完整 |
| **@modelcontextprotocol/sdk** | MCP 官方 SDK，提供 Server/Client 全部基类 |
| **Zod** | 运行时参数校验，生成 TypeScript 类型 |
| **tsx** | TypeScript 直接执行，无需编译 |
| **Transport: stdio** | 默认传输方式，Claude Desktop 原生支持 |
| **Transport: SSE (Server-Sent Events)** | 可选 HTTP 模式，支持远程部署和 Web 客户端 |

### 2.2 目录结构

```
nlog-mcp-server/
├── package.json
├── tsconfig.json
├── src/
│   ├── index.ts                  # 入口：创建 MCP Server
│   ├── config.ts                 # 环境变量配置加载
│   ├── tools/
│   │   ├── register.ts           # 注册所有 Tools
│   │   ├── semantic-search.ts    # 语义搜索 Tool
│   │   ├── rag-ask.ts            # RAG 问答 Tool
│   │   ├── list-notes.ts         # 笔记列表 Tool
│   │   ├── get-note.ts           # 笔记详情 Tool
│   │   └── knowledge-stats.ts    # 知识库统计 Tool
│   ├── resources/
│   │   ├── register.ts           # 注册所有 Resources
│   │   └── note-resource.ts      # note:///{id} Resource
│   ├── prompts/
│   │   ├── register.ts           # 注册所有 Prompts
│   │   └── kb-qa.ts              # kb_qa 提示词
│   ├── client/
│   │   └── nlog-api.ts           # nlog 后端 API HTTP 客户端
│   ├── types/
│   │   └── index.ts              # 共享类型定义
│   └── utils/
│       └── formatter.ts          # 结果格式化工具
├── mcp-config.example.json       # Claude Desktop 配置示例
├── Dockerfile
└── README.md
```

---

## 3. Tools 详细设计

### 3.1 Tool 列表

| Tool 名称 | 功能 | 对应后端 API |
|-----------|------|-------------|
| `semantic_search` | 语义搜索知识库 | `POST /api/v1/knowledge/search` |
| `rag_ask` | RAG 增强问答（获取上下文） | `POST /api/v1/knowledge/ask` |
| `list_notes` | 获取笔记列表 | `GET /api/v1/notes` |
| `get_note` | 获取笔记完整内容 | `GET /api/v1/notes/:id` |
| `get_knowledge_stats` | 获取知识库统计 | `GET /api/v1/knowledge/stats` |

### 3.2 semantic_search — 语义搜索

**描述**：在用户的知识库笔记中进行语义搜索，返回最相关的笔记片段。

**参数**（Zod Schema）：

```typescript
import { z } from 'zod';

export const SemanticSearchSchema = z.object({
  query: z.string()
    .min(1, "搜索内容不能为空")
    .max(500, "搜索内容过长")
    .describe("自然语言搜索查询，如'微服务架构选型建议'"),
  top_k: z.number()
    .int()
    .min(1)
    .max(20)
    .default(5)
    .describe("返回结果数量，默认5条"),
  notebook_id: z.number()
    .int()
    .optional()
    .describe("限定搜索目录ID，不传则搜索全部"),
});
```

**返回格式**：

```
## 语义搜索结果（共 23 条命中，Top 5）

### 1. [微服务架构设计文档](note:///5) — 相似度 92.3%
> 在微服务架构选型时，建议优先考虑 Go + Gin 作为服务框架...
_来源目录：技术文档_

### 2. [2025技术选型总结](note:///12) — 相似度 85.7%
> 对比了 Spring Cloud、Go-micro 和 gRPC 三种方案...
_来源目录：工作_
```

**实现伪代码**：

```typescript
// src/tools/semantic-search.ts
import { nlogClient } from '../client/nlog-api';
import { formatSearchResults } from '../utils/formatter';

export async function handleSemanticSearch(args: {
  query: string;
  top_k?: number;
  notebook_id?: number;
}) {
  const response = await nlogClient.post('/api/v1/knowledge/search', {
    query: args.query,
    top_k: args.top_k ?? 5,
    notebook_id: args.notebook_id,
  });

  return {
    content: [{
      type: 'text',
      text: formatSearchResults(response.data.results, response.data.total_hits),
    }],
  };
}
```

### 3.3 rag_ask — RAG 问答

**描述**：基于知识库进行检索增强生成，返回相关笔记上下文和拼接好的 System Prompt，供 AI 助手直接使用。

**参数**：

```typescript
export const RagAskSchema = z.object({
  question: z.string()
    .min(1)
    .max(1000)
    .describe("用户问题，如'Go语言微服务框架怎么选？'"),
  top_k: z.number().int().min(1).max(10).default(5),
  notebook_id: z.number().int().optional(),
});
```

**返回格式**：

```
## 知识库 RAG 上下文

根据你的笔记库，以下是相关问题答案：

### 相关笔记 1：[微服务架构设计文档](note:///5) (相关性 92.3%)
在微服务架构选型时，建议优先考虑 Go + Gin 作为服务框架，配合 gRPC 进行服务间通信。数据库层使用 GORM，缓存使用 Redis...

### 相关笔记 2：[2025技术选型总结](note:///12) (相关性 85.7%)
对比了 Spring Cloud、Go-micro 和 gRPC 三种方案，最终团队选择了 Go + Gin + gRPC 的组合...

---
_以上内容来自你的 nlog 知识库，共检索到 5 条相关记录。_
```

### 3.4 list_notes — 笔记列表

**描述**：获取用户的笔记列表，支持按目录和知识库状态筛选。

**参数**：

```typescript
export const ListNotesSchema = z.object({
  notebook_id: z.number().int().optional()
    .describe("目录ID，不传返回全部"),
  is_knowledge: z.boolean().optional()
    .describe("是否为知识库笔记"),
  keyword: z.string().optional()
    .describe("标题关键词搜索"),
  page: z.number().int().min(1).default(1),
  page_size: z.number().int().min(1).max(50).default(10),
});
```

**返回格式**：

```
## 笔记列表（第 1 页，共 3 页，总计 25 篇）

| # | 标题 | 目录 | 知识库 | 更新时间 |
|---|------|------|--------|----------|
| 1 | 会议记录 | 工作 | 已索引 | 2026-06-10 14:30 |
| 2 | 微服务架构设计文档 | 技术文档 | 已索引 | 2026-06-09 10:00 |
```

### 3.5 get_note — 笔记详情

**描述**：获取指定笔记的完整 Markdown 内容。

**参数**：

```typescript
export const GetNoteSchema = z.object({
  note_id: z.number().int().positive()
    .describe("笔记ID"),
});
```

**返回格式**：返回笔记的完整 Markdown 原文，保持原始格式。

### 3.6 get_knowledge_stats — 知识库统计

**描述**：获取当前用户的知识库概览统计。

**参数**：无

**返回格式**：

```
## 知识库概览

| 指标 | 数值 |
|------|------|
| 已启用知识库笔记 | 12 篇 |
| 已索引笔记 | 10 篇 |
| 索引中 | 1 篇 |
| 索引失败 | 1 篇 |
| 总分块数 | 85 |
| 总向量数 | 85 |
| 最近索引时间 | 2026-06-10 15:30 |
```

---

## 4. Resources 详细设计

### 4.1 笔记内容 Resource

**URI 模板**：`note:///{note_id}`

**描述**：将每篇已索引的笔记暴露为可读取的 MCP Resource，AI 可通过 URI 直接获取笔记内容。

**MIME Type**：`text/markdown`

**List 回调**：返回所有 `is_knowledge=true` 的笔记 URI 列表，AI 可以浏览并选择感兴趣的笔记。

```typescript
// src/resources/note-resource.ts
server.setRequestHandler(ListResourcesRequestSchema, async () => {
  const notes = await nlogClient.get('/api/v1/notes', {
    is_knowledge: true,
    page_size: 50, // 一次返回所有知识库笔记
  });

  return {
    resources: notes.data.list.map((note: any) => ({
      uri: `note:///${note.id}`,
      name: note.title,
      description: note.summary,
      mimeType: 'text/markdown',
    })),
  };
});

server.setRequestHandler(ReadResourceRequestSchema, async (request) => {
  const noteId = parseInt(request.params.uri.replace('note:///', ''));
  const note = await nlogClient.get(`/api/v1/notes/${noteId}`);
  return {
    contents: [{
      uri: request.params.uri,
      mimeType: 'text/markdown',
      text: note.data.content,
    }],
  };
});
```

### 4.2 知识库统计 Resource

**URI**：`knowledge://stats`

**描述**：知识库概览统计作为 Resource 暴露，AI 可以定期读取以了解知识库状态。

---

## 5. Prompts 详细设计

### 5.1 kb_qa — 知识库问答模板

**名称**：`kb_qa`

**描述**：预定义的提示词模板，引导 AI 基于用户知识库回答问题时遵循最佳实践。

**参数**：

```typescript
{
  question: string,   // 用户问题
}
```

**模板内容**：

```
你是一个基于用户个人笔记知识库的 AI 助手。

## 回答指南
1. 优先使用 `semantic_search` 工具检索用户笔记中的相关内容
2. 如果搜索结果相关性高（>80%），在回答中引用具体笔记来源
3. 如果搜索结果不够相关，使用 `list_notes` 浏览笔记列表，找到可能相关的笔记再用 `get_note` 获取完整内容
4. 回答时注明引用了哪篇笔记，使用 note:///ID 格式的链接
5. 如果知识库中没有相关信息，诚实告知用户

## 用户问题
{question}
```

---

## 6. API Client 设计

### 6.1 认证方案

MCP Server 通过以下方式认证：

```typescript
// src/client/nlog-api.ts
import axios, { AxiosInstance } from 'axios';
import { config } from '../config';

const client: AxiosInstance = axios.create({
  baseURL: config.NLOG_API_BASE_URL,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
    'Authorization': `Bearer ${config.NLOG_ACCESS_TOKEN}`,
    // 或者使用 API Key
    // 'X-API-Key': config.NLOG_API_KEY,
  },
});

// 自动刷新 Token
client.interceptors.response.use(
  (response) => response,
  async (error) => {
    if (error.response?.status === 401 && config.NLOG_REFRESH_TOKEN) {
      const { data } = await axios.post(`${config.NLOG_API_BASE_URL}/api/v1/auth/refresh`, {
        refresh_token: config.NLOG_REFRESH_TOKEN,
      });
      config.setTokens(data.data.access_token, data.data.refresh_token);
      error.config.headers['Authorization'] = `Bearer ${data.data.access_token}`;
      return client(error.config);
    }
    return Promise.reject(error);
  },
);

export { client as nlogClient };
```

### 6.2 配置加载

```typescript
// src/config.ts
import dotenv from 'dotenv';
dotenv.config();

export const config = {
  NLOG_API_BASE_URL: process.env.NLOG_API_BASE_URL || 'http://localhost:8080',
  NLOG_ACCESS_TOKEN: process.env.NLOG_ACCESS_TOKEN || '',
  NLOG_REFRESH_TOKEN: process.env.NLOG_REFRESH_TOKEN || '',
  NLOG_API_KEY: process.env.NLOG_API_KEY || '',
  setTokens(access: string, refresh: string) {
    this.NLOG_ACCESS_TOKEN = access;
    this.NLOG_REFRESH_TOKEN = refresh;
  },
};
```

---

## 7. 部署方案

### 7.1 安装与启动

#### 方式一：Claude Desktop 本地安装（stdio 模式）

**1. 构建项目**：

```bash
cd nlog-mcp-server
npm install
npm run build
```

**2. 配置 Claude Desktop**（`claude_desktop_config.json`）：

```json
{
  "mcpServers": {
    "nlog-kb": {
      "command": "npx",
      "args": ["tsx", "/path/to/nlog-mcp-server/src/index.ts"],
      "env": {
        "NLOG_API_BASE_URL": "https://your-nlog-server.com",
        "NLOG_ACCESS_TOKEN": "your-jwt-token",
        "NLOG_REFRESH_TOKEN": "your-refresh-token"
      }
    }
  }
}
```

**3. 重启 Claude Desktop**，即可在对话中使用 nlog 知识库。

#### 方式二：SSE 模式独立部署

```bash
# 以 HTTP 服务器模式启动，支持远程调用
npm run start:sse -- --port 3000
```

客户端通过 `http://localhost:3000/sse` 连接。

### 7.2 Docker 部署

```dockerfile
# Dockerfile
FROM node:20-alpine AS builder
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM node:20-alpine
WORKDIR /app
COPY --from=builder /app/dist ./dist
COPY --from=builder /app/node_modules ./node_modules
COPY package.json ./
EXPOSE 3000
ENV NODE_ENV=production
CMD ["node", "dist/index.js", "--mode", "sse", "--port", "3000"]
```

### 7.3 docker-compose 集成

在 nlog 主项目 `docker-compose.yml` 中增加 MCP 服务：

```yaml
  # ========== MCP Server ==========
  mcp-server:
    build:
      context: ./nlog-mcp-server
      dockerfile: Dockerfile
    image: nlog-mcp-server:latest
    container_name: nlog-mcp-server
    restart: always
    environment:
      NLOG_API_BASE_URL: http://backend:8080
      NLOG_API_KEY: ${MCP_API_KEY:-mcp-internal-key}
    ports:
      - "3000:3000"
    depends_on:
      - backend
    networks:
      - nlog-network
```

---

## 8. 安全方案

### 8.1 API Key 认证

MCP Server 与 nlog Backend 之间通过 API Key 认证（JWT 轮换成本高，MCP 场景推荐长期 API Key）：

1. 用户在 nlog 网页端生成 API Key（`/settings/api-keys`）
2. 将 API Key 配置到 MCP Server 环境变量 `NLOG_API_KEY`
3. MCP Server 所有请求携带 `X-API-Key` Header

### 8.2 后端 API Key 认证中间件

```go
// internal/middleware/api_key.go
func APIKeyAuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        apiKey := c.GetHeader("X-API-Key")
        if apiKey == "" {
            // 回退到 JWT 认证
            AuthMiddleware()(c)
            return
        }
        // 验证 API Key
        keyHash := hashSHA256(apiKey)
        userID, err := redisClient.Get(ctx, "apikey:"+keyHash).Int64()
        if err != nil {
            c.AbortWithStatusJSON(401, gin.H{"code": 401, "msg": "API Key 无效"})
            return
        }
        c.Set("user_id", userID)
        c.Set("auth_method", "api_key")
        c.Next()
    }
}
```

### 8.3 安全实践

| 措施 | 说明 |
|------|------|
| API Key 加密存储 | API Key 使用 SHA256 哈希存储，不存明文 |
| 最小权限原则 | MCP 服务仅授予知识库读取权限，不可创建/修改/删除笔记 |
| 速率限制 | MCP 请求限流 50次/分钟（高于普通用户） |
| 日志脱敏 | API Key 在日志中脱敏为 `sk-***xxx` |
| HTTPS 强制 | 生产环境 MCP Server 与 Backend 之间必须走 HTTPS |

---

## 9. 使用场景示例

### 场景 1：AI 自动查询用户笔记

**用户**（在 Claude Desktop 中）：
> 我之前记录的微服务架构选型建议是什么？

**AI 处理流程**：
1. AI 调用 `semantic_search({ query: "微服务架构选型建议", top_k: 5 })`
2. MCP Server 转发到 nlog Backend 的向量检索 API
3. 返回 5 条最相关的笔记片段
4. AI 基于这些片段组织回答，并引用 `note:///5`

### 场景 2：RAG 增强问答

**用户**：
> 根据我的笔记，Go 语言中如何处理并发？

**AI 处理流程**：
1. AI 调用 `rag_ask({ question: "Go 语言中如何处理并发", top_k: 5 })`
2. MCP Server 返回拼接好的 System Prompt + 相关上下文
3. AI 基于上下文生成回答

### 场景 3：浏览知识库

**AI 发起**（AI 初次了解用户知识库）：
1. AI 调用 `get_knowledge_stats()` 获取概览
2. AI 调用 `list_notes({ is_knowledge: true })` 浏览已索引笔记
3. AI 对感兴趣的笔记调用 `get_note({ note_id: 5 })` 获取完整内容
4. AI 记住用户的知识领域，后续对话中主动引用

---

## 10. MCP Server 入口代码

```typescript
// src/index.ts
import { Server } from '@modelcontextprotocol/sdk/server/index.js';
import { StdioServerTransport } from '@modelcontextprotocol/sdk/server/stdio.js';
import { SSEServerTransport } from '@modelcontextprotocol/sdk/server/sse.js';
import {
  CallToolRequestSchema,
  ListToolsRequestSchema,
  ListResourcesRequestSchema,
  ReadResourceRequestSchema,
  ListPromptsRequestSchema,
  GetPromptRequestSchema,
} from '@modelcontextprotocol/sdk/types.js';
import { registerTools } from './tools/register.js';
import { registerResources } from './resources/register.js';
import { registerPrompts } from './prompts/register.js';

const server = new Server(
  {
    name: 'nlog-mcp-server',
    version: '1.0.0',
  },
  {
    capabilities: {
      tools: {},
      resources: {},
      prompts: {},
    },
  },
);

// 注册 Tools
registerTools(server);
// 注册 Resources
registerResources(server);
// 注册 Prompts
registerPrompts(server);

// 启动
async function main() {
  const mode = process.argv.includes('--mode') 
    ? process.argv[process.argv.indexOf('--mode') + 1] 
    : 'stdio';

  if (mode === 'sse') {
    const port = parseInt(process.argv[process.argv.indexOf('--port') + 1]) || 3000;
    const transport = new SSEServerTransport({ port });
    await server.connect(transport);
    console.log(`nlog MCP Server running on http://localhost:${port}/sse`);
  } else {
    const transport = new StdioServerTransport();
    await server.connect(transport);
    console.error('nlog MCP Server started (stdio mode)');
  }
}

main().catch(console.error);
```

---

## 11. package.json

```json
{
  "name": "nlog-mcp-server",
  "version": "1.0.0",
  "description": "MCP Server for nlog - AI Knowledge Base over Markdown Notes",
  "main": "dist/index.js",
  "type": "module",
  "scripts": {
    "build": "tsc",
    "start": "node dist/index.js",
    "start:sse": "node dist/index.js --mode sse --port 3000",
    "dev": "tsx src/index.ts"
  },
  "dependencies": {
    "@modelcontextprotocol/sdk": "^1.0.0",
    "axios": "^1.7.0",
    "dotenv": "^16.4.0",
    "zod": "^3.23.0"
  },
  "devDependencies": {
    "@types/node": "^20.14.0",
    "tsx": "^4.15.0",
    "typescript": "^5.4.0"
  }
}
```

---

> **文档版本**：v1.0  
> **编写日期**：2026-06-10  
> **适用范围**：MCP 服务开发团队（TypeScript + Node.js 开发）  
> **依赖文档**：[PRD-笔记产品设计文档](./PRD-笔记产品设计文档.md) v2.0

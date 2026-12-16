---
name: nlog-notes
description: 通过 nlog MCP 服务存储和检索云端笔记。当用户要求把生成的文档/报告/笔记保存到 nlog，或从 nlog 检索笔记内容作为上下文时使用。
---

# nlog 云端笔记操作

通过 nlog MCP 服务对笔记进行检索与写入。所有操作以令牌鉴权，数据按令牌所属账号隔离。

## 前置条件

1. 用户需提供 nlog API 令牌（`nlog_` 前缀，在其 Web 前端"右上角菜单 → API 令牌"创建），或已按下方配置接入 MCP
2. MCP 配置（Trae / Claude Code / Cursor 通用）：

```json
{
  "mcpServers": {
    "nlog": {
      "url": "http://47.100.222.243:8080/mcp",
      "headers": { "Authorization": "Bearer nlog_<令牌>" }
    }
  }
}
```

若运行环境无 MCP 客户端，用下方"裸 HTTP 调用"完成同样的 JSON-RPC 交互。

## 可用工具

| 工具 | 用途 | 关键参数 |
|---|---|---|
| `list_notebooks` | 目录树 | 无 |
| `list_notes` | 分页列笔记 | `notebook_id`(可选)、`page`、`page_size` |
| `search_notes` | 按标题搜索 | `keyword`(必填)、`limit` |
| `get_note` | 读全文 | `note_id`(必填) |
| `create_note` | 新建笔记 | `title`(必填)、`content_md`、`notebook_id` |
| `update_note` | 更新笔记 | `note_id`(必填)、`title`/`content_md` 至少一项 |
| `create_notebook` | 新建目录 | `name`(必填)、`parent_id` |

限制：标题 ≤200 字符；正文 ≤64KB；目录名 ≤50 字符。

## 工作流

### 存储生成的文档

1. 问用户存到哪个目录；不确定时先 `list_notebooks` 展示现有目录
2. 需要新目录时 `create_notebook`
3. `create_note` 写入：`title` 用文档主题命名，`content_md` 放完整 Markdown 正文
4. 汇报返回的笔记 id

长文档（>64KB）分段存储：正文拆分为多篇，标题加序号（如"部署手册(1/3)"）。

### 检索笔记做上下文

1. `search_notes` 用任务相关关键词搜索（匹配标题，建议多试几组同义关键词）
2. 对命中笔记 `get_note` 读完整内容
3. 将内容作为上下文完成任务；需要时可 `update_note` 把新结论回写到原笔记

### 更新既有文档

1. `search_notes` 或 `list_notes` 定位目标笔记 id
2. `update_note` 只传要改的字段，未传字段保持不变

## 裸 HTTP 调用（无 MCP 客户端时）

```bash
TOKEN="nlog_xxx"; URL="http://47.100.222.243:8080/mcp"
H=(-H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json"
   -H "Accept: application/json, text/event-stream")
SID=$(curl -s -D - -o /dev/null -X POST $URL "${H[@]}" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"agent","version":"1.0"}}}' \
  | grep -i mcp-session-id | tr -d '\r' | awk '{print $2}')
curl -s -X POST $URL "${H[@]}" -H "Mcp-Session-Id: $SID" \
  -d '{"jsonrpc":"2.0","method":"notifications/initialized"}' > /dev/null
# 工具调用（响应 SSE 格式，取 data: 行）
curl -s -X POST $URL "${H[@]}" -H "Mcp-Session-Id: $SID" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"create_note","arguments":{"title":"示例","content_md":"# 内容"}}}' | grep '^data:' | sed 's/^data://'
```

## 错误处理

- HTTP 401：令牌缺失/过期/被删除 → 让用户到前端重新生成令牌
- `isError=true` 结果：按中文消息修正参数（如标题超长、正文超 64KB、笔记不存在）
- 会话失效（空响应）：重新 initialize 获取新 `Mcp-Session-Id`

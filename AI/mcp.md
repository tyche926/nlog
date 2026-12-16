# nlog MCP 服务文档

nlog 云端笔记服务通过内嵌 MCP Server（Streamable HTTP）向 AI agent 开放笔记的检索与写入能力。

## 服务信息

| 项目 | 值 |
|---|---|
| MCP 端点 | `http://47.100.222.243:8080/mcp` |
| 协议 | MCP Streamable HTTP（protocolVersion `2025-03-26`） |
| 鉴权 | `Authorization: Bearer nlog_xxx` 或 `X-API-Token: nlog_xxx` |
| Server 名 | `nlog`，版本 `1.0.0` |
| Web 前端 | http://47.100.222.243:8089 |

## 获取令牌

1. 浏览器登录前端 → 右上角用户菜单 → **API 令牌**
2. 新建令牌：名称自定（≤64 字符），有效期 **7/15/30 天**（上限 30 天）
3. 明文令牌（`nlog_` 前缀）**仅创建时显示一次**，请立即保存
4. 令牌可随时在设置页删除，删除后使用该令牌的 agent **立即失权**；服务端仅存 sha256，明文丢失只能作废重建

也可用 API 管理（需先 `POST /api/v1/auth/login` 拿 JWT）：

```bash
# 创建
curl -X POST http://47.100.222.243:8080/api/v1/tokens \
  -H "Authorization: Bearer <access_token>" -H "Content-Type: application/json" \
  -d '{"name":"my-agent","expires_in_days":30}'
# 列表 / 删除
curl http://47.100.222.243:8080/api/v1/tokens -H "Authorization: Bearer <access_token>"
curl -X DELETE http://47.100.222.243:8080/api/v1/tokens/<id> -H "Authorization: Bearer <access_token>"
```

## 客户端接入配置

```json
{
  "mcpServers": {
    "nlog": {
      "url": "http://47.100.222.243:8080/mcp",
      "headers": { "Authorization": "Bearer nlog_<你的令牌>" }
    }
  }
}
```

## 工具参考（7 个）

数据隔离：每个令牌绑定其创建者账号，agent 只能访问该账号的笔记。

### 检索类

**list_notebooks** — 获取目录树（含子目录层级与各目录笔记数）。无参数。
返回：`{"tree":[{"id","name","parent_id","note_count","children":[...]}]}`

**list_notes** — 分页列出笔记（按更新时间倒序）。
参数：`notebook_id`（可选，不传=全部，`0`=未分类）、`page`（默认 1）、`page_size`（默认 20，最大 50）
返回：`{"list":[{"id","title","notebook_id","notebook_name","updated_at"}],"pagination":{...}}`

**search_notes** — 按关键词搜索笔记**标题**。
参数：`keyword`（必填）、`limit`（默认 10，最大 50）
返回：`{"list":[{"id","title","summary","updated_at"}],"total":N}`

**get_note** — 读取笔记完整内容。
参数：`note_id`（必填）
返回：`{"id","notebook_id","notebook_name","title","content_md","summary","version","created_at","updated_at"}`

### 写入类

**create_note** — 新建 Markdown 笔记。
参数：`title`（必填，≤200 字符）、`content_md`（可选，≤64KB）、`notebook_id`（可选，不传=未分类）
返回：`{"id","title","notebook_id"}`

**update_note** — 更新标题和/或正文（未提供字段保持不变）。
参数：`note_id`（必填）、`title` / `content_md`（至少一项）
返回：`{"id","title","version","updated_at"}`

**create_notebook** — 新建目录。
参数：`name`（必填，≤50 字符）、`parent_id`（可选，不传=根级）
返回：`{"id","name","parent_id"}`

### 错误处理

业务错误以 MCP `isError=true` 结果返回中文消息（如 `title 不能为空`、`正文超过 64KB 上限`、`笔记不存在`）；鉴权失败返回 HTTP 401。

## 无 MCP 客户端时的裸 HTTP 调用（JSON-RPC）

```bash
TOKEN="nlog_xxx"; URL="http://47.100.222.243:8080/mcp"
H=(-H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json"
   -H "Accept: application/json, text/event-stream")

# 1. 握手，取会话 ID
SID=$(curl -s -D - -o /dev/null -X POST $URL "${H[@]}" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"my-agent","version":"1.0"}}}' \
  | grep -i mcp-session-id | tr -d '\r' | awk '{print $2}')
curl -s -X POST $URL "${H[@]}" -H "Mcp-Session-Id: $SID" \
  -d '{"jsonrpc":"2.0","method":"notifications/initialized"}' > /dev/null

# 2. 调用工具（响应为 SSE：取 data: 行解析 JSON）
curl -s -X POST $URL "${H[@]}" -H "Mcp-Session-Id: $SID" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"search_notes","arguments":{"keyword":"部署"}}}' | grep '^data:' | sed 's/^data://'
```

注意：必须携带握手返回的 `Mcp-Session-Id` 头；会话失效时重新 initialize 即可。

## 典型工作流

**存储生成的文档**：`create_notebook`（如需归类）→ `create_note`
**检索笔记做上下文**：`search_notes`（找相关笔记）→ `get_note`（读全文）
**更新既有文档**：`list_notes` 或 `search_notes` 定位 → `update_note`

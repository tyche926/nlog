# nlog MCP 服务文档

nlog 云端笔记服务通过内嵌 MCP Server（Streamable HTTP）向 AI agent 开放笔记的检索与写入能力，业务逻辑复用现有笔记服务，不引入独立存储。

## 一、服务信息

| 项目 | 值 |
|---|---|
| MCP 端点 | `http://47.100.222.243:8080/mcp` |
| Web 前端（创建令牌） | http://47.100.222.243:8089 |
| 健康检查 | `GET http://47.100.222.243:8080/api/v1/health` |
| 协议 | MCP Streamable HTTP，`protocolVersion: 2025-03-26` |
| 鉴权 | `Authorization: Bearer nlog_xxx`，或 `X-API-Token: nlog_xxx` |
| Server 标识 | `nlog` / `1.1.0` |
| 传输方法 | POST（JSON-RPC，响应为纯 JSON）、DELETE（实测返回 200，但不会使会话失效） |

**URL 替换规则**：地址为 `http://<host>:<port>/mcp`。自建或本地部署时替换 `host:port` 即可，例如本地 docker compose 默认是 `http://localhost:8080/mcp`。

**限流差异**：`/api/v1/*` 接口限流 100 次/分钟；`/mcp` 端点不在该限流组内，agent 高频读写不会触发 429。

## 二、获取令牌

令牌由用户在 Web 前端自助创建，agent 无法自行生成：

1. 浏览器登录前端 → 右上角用户菜单 → **API 令牌**
2. 点"新建令牌"，填名称（≤64 字符）、选有效期（前端预设 7/15/30 天）
3. 明文 `nlog_xxx`（共 69 字符）**仅创建时返回一次**，服务端只存 sha256，丢失只能作废重建
4. 令牌可随时删除，删除后使用它的 agent **立即失权**

也可用 HTTP API 管理（需先 `POST /api/v1/auth/login` 取 JWT）：

```bash
# 创建：expires_in_days 接受 1–30 任意整数，超出报错
curl -s -X POST http://47.100.222.243:8080/api/v1/tokens \
  -H "Authorization: Bearer <access_token>" -H "Content-Type: application/json" \
  -d '{"name":"my-agent","expires_in_days":30}'
# → 201，data: {id, name, token, expires_at, created_at}

# 列表：data.list 元素含 {id,user_id,name,expires_at,last_used_at,created_at}，不含 secret
curl -s http://47.100.222.243:8080/api/v1/tokens -H "Authorization: Bearer <access_token>"

# 删除：只能删自己的，删除他人返回 404
curl -s -X DELETE http://47.100.222.243:8080/api/v1/tokens/<id> -H "Authorization: Bearer <access_token>"
```

## 三、客户端接入

### 通用配置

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

### 各客户端落地

| 客户端 | 接入方式 |
|---|---|
| Trae | 项目 `.trae/mcp.json`，或客户端 MCP 设置面板粘贴上方 JSON |
| Cursor | `~/.cursor/mcp.json` |
| Claude Code | `claude mcp add --transport http nlog http://47.100.222.243:8080/mcp --header "Authorization: Bearer nlog_xxx"` |
| 其他 | 支持 MCP Streamable HTTP + 自定义 Header 的客户端均可 |

### 接入自检

连上后先调 `list_notebooks`（无参数）：返回 `{"tree":[...]}` 即连通；报 401 说明令牌错误/过期/已删除；也可先 `curl http://47.100.222.243:8080/api/v1/health` 确认服务存活。

## 四、鉴权与数据隔离

- 每个令牌绑定其创建者账号，agent 只能读写该账号的笔记，无法跨账号访问
- 鉴权在 `APITokenAuth` 中间件完成：无 `nlog_` 前缀直接 401（不查库）；有效则刷新令牌 `last_used_at`
- 失败响应为 JSON：`{"code":401,"msg":"API Token 无效|已过期","request_id":"..."}`
- `X-API-Token` 头优先级高于 `Authorization`

**安全提示**：令牌等同该账号的笔记读写权限，不得写入代码仓库或日志；当前链路为 HTTP 明文，跨公网传输敏感内容前需评估；有效期最长 30 天，到期失效，需定期轮换。

## 五、工具参考（8 个）

结果统一为 JSON 字符串，放在 `result.content[0].text`，需解析后使用。

### 检索类

**list_notebooks** — 获取目录树（含子目录层级与各目录笔记数）。无参数。
返回：`{"tree":[{"id","name","parent_id","note_count","children":[...]}]}`

**list_notes** — 分页列出笔记（按更新时间倒序）。
参数：`notebook_id`（可选，不传=全部，`0`=未分类）、`page`（默认 1）、`page_size`（默认 20，最大 50）
返回：`{"list":[{"id","title","notebook_id","notebook_name","updated_at"}],"pagination":{...}}`

**search_notes** — 按关键词搜索笔记**标题**（SQL `title LIKE %keyword%`，不检索正文）。
参数：`keyword`（必填，去空格后非空）、`limit`（默认 10，最大 50）
返回：`{"list":[{"id","title","summary","updated_at"}],"total":N}`
注意：正文内容搜不到，需配合 `list_notes` 翻页 + `get_note` 读取。

**get_note** — 读取笔记完整内容与元信息。
参数：`note_id`（必填）
返回：`{"id","notebook_id","notebook_name","title","content_md","summary","version","created_at","updated_at"}`

### 写入类

**create_note** — 新建 Markdown 笔记。
参数：`title`（必填，≤200 字符）、`content_md`（可选，≤64KB/65535 字节，不传=空笔记）、`notebook_id`（可选，不传或 `0`=未分类）
返回：`{"id","title","notebook_id"}`
说明：只提交 Markdown 原文，服务端自动渲染 HTML 并生成摘要（用于列表/搜索展示）；`notebook_id` 指向不存在的目录返回 `目标目录不存在`。

**update_note** — 更新标题和/或正文，未提供的字段保持不变。
参数：`note_id`（必填）、`title` / `content_md`（至少提供一项）
返回：`{"id","title","version","updated_at"}`
说明：内部先读当前版本再整行提交，已做乐观锁处理；`version` 每次更新递增。

**create_notebook** — 新建目录。
参数：`name`（必填，≤50 字符）、`parent_id`（可选，不传或 `0`=根级）
返回：`{"id","name","parent_id"}`

**delete_notebook** — 删除目录（v1.1.0 新增）：**软删除移入回收站**（30 天后自动清理），目录下的笔记移动到"未分类"。
参数：`notebook_id`（必填，目录不存在返回 `目录不存在`）
返回：`{"deleted":true,"notebook_id":N,"moved_notes_count":N}`
注意：① 笔记不会随目录一起恢复（移入回收站时已脱离目录）；② 恢复/彻底删除需到 Web 前端回收站操作；③ 操作前建议先 `list_notes?notebook_id=` 确认影响范围，并在有多个候选目录时向用户确认。

### 参数规则

- `notebook_id`：不传=全部/未指定；`0`=**未分类**；>0=指定目录
- id 类参数（`note_id` / `notebook_id` / `parent_id`）传数字或数字字符串均可，服务端按数值解析
- 长度限制：标题 ≤200 字符；正文 ≤64KB；目录名 ≤50 字符；令牌名 ≤64 字符

### 能力边界（当前不支持）

- ❌ 删除笔记（`delete_notebook` 已支持删除目录）、移动笔记、重命名目录
- ❌ 回收站（查看 / 恢复 / 彻底删除）
- ❌ 导入导出（Markdown / HTML / PDF）
- ❌ 正文全文检索（`search_notes` 只匹配标题）
- ❌ 知识库向量检索（服务端预留接口统一返回 501）

以上操作需在 Web 前端完成。

### 响应结构

| 场景 | 形态 |
|---|---|
| 成功 | `result.content[0].text` 为业务 JSON 字符串 |
| 工具业务错误 | `result.isError = true`，`content[0].text` 为中文错误文案（如 `title 不能为空`、`标题不能超过200个字符`、`正文超过 64KB 上限`、`笔记不存在`） |
| 鉴权失败 | HTTP 401，JSON `{code, msg, request_id}`（在 MCP 层之前拦截） |
| 会话失效 | 空响应，需重新 `initialize` |

## 六、裸 HTTP 调用（JSON-RPC）

**实测（2025-12）：响应为纯 JSON（`Content-Type: application/json`），任何 Accept 组合都不返回 SSE，直接解析 JSON 即可，不要 `grep '^data:'`。** 需携带握手返回的 `Mcp-Session-Id`（形式校验：缺失报 400 纯文本 `Missing session ID`，服务端不校验其真实性）。

```bash
TOKEN="nlog_xxx"; URL="http://47.100.222.243:8080/mcp"
H=(-H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json"
   -H "Accept: application/json")

# 1. 握手，取会话 ID
SID=$(curl -s -D - -o /dev/null -X POST $URL "${H[@]}" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"my-agent","version":"1.0"}}}' \
  | grep -i mcp-session-id | tr -d '\r' | awk '{print $2}')
curl -s -X POST $URL "${H[@]}" -H "Mcp-Session-Id: $SID" \
  -d '{"jsonrpc":"2.0","method":"notifications/initialized"}' > /dev/null

# 2. 列工具（可选，用于确认 8 个工具均可用）
curl -s -X POST $URL "${H[@]}" -H "Mcp-Session-Id: $SID" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}'

# 3. 调用工具（响应为纯 JSON，直接解析）
curl -s -X POST $URL "${H[@]}" -H "Mcp-Session-Id: $SID" \
  -d '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"search_notes","arguments":{"keyword":"部署"}}}'

# 4. 关闭会话（可选，实测返回 200 但不会使旧会话失效）
curl -s -X DELETE $URL "${H[@]}" -H "Mcp-Session-Id: $SID"
```

会话失效时重新 `initialize` 获取新 `Mcp-Session-Id` 即可。

## 七、排障

| 现象 | 原因 | 处理 |
|---|---|---|
| HTTP 401 | 令牌缺失 / 过期 / 被删除 / 缺少 `nlog_` 前缀 | 到前端重新生成令牌并更新配置 |
| 工具返回 `isError: true` | 参数或业务错误 | 按 `content[0].text` 的中文消息修正参数 |
| 响应为空 | `Mcp-Session-Id` 过期或未携带 | 重新 `initialize`，后续请求一律带上该头 |
| 连接被拒 / 超时 | 地址端口错误、安全组未放行 | 核对 URL（默认 8080）与云主机安全组入方向规则 |
| 搜索无结果 | 只匹配标题 | 换关键词，或 `list_notes` 翻页后 `get_note` 确认 |

## 八、典型工作流

| 场景 | 步骤 |
|---|---|
| 存储生成的文档 | `list_notebooks`（选目录）→ 需要时 `create_notebook` → `create_note` |
| 检索笔记做上下文 | `search_notes`（找标题）→ `get_note`（读全文）；标题搜不到时 `list_notes` 翻页 |
| 更新既有文档 | `search_notes` / `list_notes` 定位 → `get_note` 看现状 → `update_note` |
| 长文档（>64KB） | 拆成多篇，标题加序号（如"部署手册(1/3)"），同目录存放 |

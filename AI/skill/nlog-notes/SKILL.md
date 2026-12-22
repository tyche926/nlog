---
name: nlog-notes
description: 通过 nlog MCP 服务存储和检索云端笔记，使用前必须先向用户询问访问令牌。当用户要求把生成的文档/报告/笔记保存到 nlog，或从 nlog 检索笔记内容作为上下文时使用。
---

# nlog 云端笔记操作

nlog 是云端 Markdown 笔记服务，通过内嵌 MCP Server（Streamable HTTP）向 AI agent 开放目录浏览、笔记检索与写入能力。

## ⚠️ 使用前提：必须先向用户询问访问令牌

**agent 在首次调用本服务的任何接口/工具之前，必须先向用户当面询问访问令牌（`nlog_xxx`），不得擅自开始读写。** 具体要求：

1. **先问后用**：每次新会话首次访问 nlog 前，用提问工具或直接追问用户索要令牌；说明用途与落点（如"我需要把文档存入 nlog，请提供访问令牌"）
2. **禁止替代来源**：不得猜测/拼接令牌，不得从历史对话、记忆文件、示例代码或文档注释中复用旧令牌（令牌有效期最长 30 天且可随时作废，历史令牌大概率已失效）
3. **用户没有令牌时**：引导用户到 Web 前端创建（见「一、1. 获取 API 令牌」）；若用户同意由 agent 代走 HTTP 接口创建，需用户提供账号凭证并明确授权后才能执行
4. **令牌保管**：仅当前会话内存使用；不写入代码、配置、commit、日志；展示时脱敏（`nlog_x***`）
5. **鉴权失败（401）**：不要重试猜测，回到用户处确认令牌是否过期/被删，索取新令牌或请用户重建

## 服务信息

| 项目 | 值 |
|---|---|
| MCP 端点 | `http://47.100.222.243:8080/mcp` |
| Web 前端（创建令牌） | http://47.100.222.243:8089 |
| 协议 | MCP Streamable HTTP，`protocolVersion: 2025-03-26` |
| 鉴权 | `Authorization: Bearer nlog_xxx`，或 `X-API-Token: nlog_xxx` |
| Server 标识 | `nlog` / `1.1.0` |
| 数据隔离 | 每个令牌绑定其创建者账号，只能读写该账号的笔记 |

自建实例替换 `host:port` 即可（如本地 compose 部署为 `http://localhost:8080/mcp`）。实测要点：端点走 POST（JSON-RPC，**响应为纯 JSON，不是 SSE**）与 DELETE（返回 200，但实测并不会使会话失效）。

---

## 一、接入方式

### 1. 获取 API 令牌

令牌由用户在 Web 前端自助创建，agent 无法自行生成：

1. 浏览器登录前端 → 右上角用户菜单 → **API 令牌**
2. 点"新建令牌"，填名称（≤64 字符）、选有效期（1–30 天，上限 30 天）
3. 明文 `nlog_xxx`（69 字符）**仅创建时显示一次**，服务端只存 sha256，丢失只能作废重建
4. 令牌可随时删除，删除后使用它的 agent **立即失权**

若用户只有账号密码，可代其走 HTTP：先 `POST /api/v1/auth/login` 取 JWT，再 `POST /api/v1/tokens` 创建令牌。
```bash
# 1) 登录取 JWT —— 字段是 email + password，不是 username
curl -X POST http://47.100.222.243:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"<账号邮箱>","password":"<密码>"}'
#    响应取 JWT：优先 data.token.access_token，若为扁平结构则取 data.access_token

# 2) 用 JWT 创建 API 令牌
curl -X POST http://47.100.222.243:8080/api/v1/tokens \
  -H "Authorization: Bearer <JWT>" -H "Content-Type: application/json" \
  -d '{"name":"my-agent","expires_in_days":30}'      # 响应 data.token 即明文 nlog_xxx
```

### 2. 客户端接入（有 MCP 客户端时优先）

通用配置形态：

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

各客户端落地位置：

| 客户端 | 接入方式 |
|---|---|
| Trae | 项目 `.trae/mcp.json` 或客户端的 MCP 设置面板，粘贴上面的 JSON |
| Cursor | `~/.cursor/mcp.json`，粘贴上面的 JSON |
| Claude Code | `claude mcp add --transport http nlog http://47.100.222.243:8080/mcp --header "Authorization: Bearer nlog_xxx"` |
| WorkBuddy | `~/.workbuddy/mcp.json` 的 mcpServers 粘贴上面的 JSON，然后在连接器管理页顶部自定义连接器里点"信任" |
| 其他 | 凡支持 MCP Streamable HTTP + 自定义 Header 的客户端均可 |

**接入自检**：连上后先调 `list_notebooks`（无参数）——返回 `{"tree":[...]}` 即成功；若报 401 说明令牌错/过期/被删。

**未配置不报错**：本环境 mcp.json 默认是 `{"mcpServers":{}}`，没配过就是空的——agent 发现没有任何 nlog 工具时，应先引导用户按上面步骤配置，而不是报"服务不可用"。

### 3. 裸 HTTP 接入（无 MCP 客户端时）

流程：先 `initialize` 取 `Mcp-Session-Id` 并复用。**实测行为（2025-12 真实服务验证）**：

- 响应是**纯 JSON**（`Content-Type: application/json`）——三种 Accept 组合（`application/json, text/event-stream` / `text/event-stream` / 不带）实测均返回 JSON，**没有任何 `data:` 行，不要按 SSE 解析**
- SID 为形式校验：缺失时报 400 纯文本 `Missing session ID`（非 JSON）；带伪造 SID 也能正常返回；每次 `initialize` 生成新 SID，复用同一个即可

```bash
TOKEN="nlog_xxx"; URL="http://47.100.222.243:8080/mcp"
H=(-H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json"
   -H "Accept: application/json")
SID=$(curl -s -D - -o /dev/null -X POST $URL "${H[@]}" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"agent","version":"1.0"}}}' \
  | grep -i mcp-session-id | tr -d '\r' | awk '{print $2}')
curl -s -X POST $URL "${H[@]}" -H "Mcp-Session-Id: $SID" \
  -d '{"jsonrpc":"2.0","method":"notifications/initialized"}' > /dev/null
# 工具调用：响应是纯 JSON，直接解析（不要 grep '^data:'，服务端不走 SSE）
curl -s -X POST $URL "${H[@]}" -H "Mcp-Session-Id: $SID" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"list_notebooks","arguments":{}}}' \
  | python3 -c "import sys,json;r=json.load(sys.stdin);print(json.dumps(json.loads(r['result']['content'][0]['text']),ensure_ascii=False,indent=2))"
```

---

## 二、能力清单

### 工具总表

结果统一放在 `result.content[0].text`（JSON 字符串），需先解析再使用。

| 工具 | 作用 | 参数（默认/上限） | 返回 |
|---|---|---|---|
| `list_notebooks` | 目录树 | 无 | `{"tree":[{id,name,parent_id,note_count,children:[...]}]}` |
| `list_notes` | 分页列笔记，按更新时间倒序 | `notebook_id`(可选)、`page`(1)、`page_size`(20，≤50) | `{"list":[{id,title,notebook_id,notebook_name,updated_at}],"pagination":{...}}` |
| `search_notes` | **按标题**关键词搜索 | `keyword`(必填)、`limit`(10，≤50) | `{"list":[{id,title,summary,updated_at}],"total":N}` |
| `get_note` | 读完整内容 | `note_id`(必填) | `{id,notebook_id,notebook_name,title,content_md,summary,version,created_at,updated_at}` |
| `create_note` | 新建笔记 | `title`(必填)、`content_md`(可选)、`notebook_id`(可选) | `{id,title,notebook_id}` |
| `update_note` | 改标题和/或正文 | `note_id`(必填)、`title`/`content_md` 至少一项 | `{id,title,version,updated_at}` |
| `create_notebook` | 新建目录 | `name`(必填)、`parent_id`(可选) | `{id,name,parent_id}` |
| `delete_notebook` | 删除目录（v1.1.0 新增，移入回收站） | `notebook_id`(必填) | `{deleted:true,notebook_id,moved_notes_count}` |

### 参数规则

- `notebook_id`：不传=全部/未指定；`0`=**未分类**目录；>0=指定目录
- id 类参数（`note_id`/`notebook_id`/`parent_id`）传数字或数字字符串均可
- 长度限制：标题 ≤200 字符，正文 ≤64KB（65535 字节），目录名 ≤50 字符，令牌名 ≤64 字符
- `content_md` 只提交 Markdown 原文，**服务端自动渲染 HTML 并生成摘要**，无需自行转换
- `create_note` 指定不存在的 `notebook_id` 会返回 `目标目录不存在`

### 能力边界（当前不支持，不要尝试）

- ❌ 删除笔记、移动笔记到其他目录、重命名目录
- ❌ 回收站（查看/恢复/彻底删除）——`delete_notebook` 只是移入回收站，恢复需引导用户到 Web 前端
- ❌ 导入导出（Markdown/HTML/PDF 导出）
- ❌ 全文检索正文：`search_notes` 只匹配**标题**（SQL `title LIKE %kw%`），正文内容搜不到
- ❌ 知识库向量检索接口（服务端返回 501）

### delete_notebook 使用注意（v1.1.0）

- 语义是**移入回收站**（30 天后自动清理），目录下笔记移动到"未分类"，笔记不会随目录恢复
- 删除前建议先 `list_notes` + `notebook_id` 确认影响范围；存在多个候选目录或目录非空时，**先向用户确认再删**
- 目录不存在时返回错误文案 `目录不存在`

需要上述操作时，请引导用户到 Web 前端完成。

### 实测行为与已知缺陷（2025-12 真实服务验证）

- 未知工具 → 顶层 JSON-RPC error `-32602`（不是 `isError`）；未知方法 → `-32601`。排查时先看顶层 `error` 字段
- 客户端传非法 `protocolVersion` 时服务端自动协商（实测降级为 2025-11-25），不报错
- ⚠️ **已知缺陷：新建目录的 `note_count` 恒为 0**（往里写笔记后也不更新，老目录计数正常）。不要依赖该字段判断"哪个目录有内容"，用 `list_notes?notebook_id=` 实查

---

## 三、工作流

### 存储生成的文档

1. 确认落点：不确定目录时先 `list_notebooks` 展示现有目录，问用户存哪里（或按主题选一个已有目录）
2. 需要新目录时 `create_notebook`（`parent_id` 可选，不传=根级）
3. `create_note` 写入：`title` 用文档主题命名，`content_md` 放完整 Markdown 正文
4. 汇报返回的笔记 `id` 供用户核对

约定：
- 长文档超 64KB 时**分段存储**：拆成多篇，标题加序号（如"部署手册(1/3)"），同目录存放，每篇首行注明上一篇/下一篇 id
- 同一主题多次迭代时优先 `update_note` 覆盖原笔记，而非新建重复笔记
- 批量写入时逐篇调用、每篇检查返回 id，不要并发轰炸

### 检索笔记做上下文

1. `search_notes` 用任务相关关键词搜标题——关键词取用户问题里的**名词短语**，一次最多试 2–3 组同义词
2. 命中后 `get_note` 读全文（列表/搜索结果只有摘要，不足以作上下文）
3. **标题搜不到时**，改用 `list_notes` 按时间倒序翻页（`page_size` 可用 50），按标题人工筛选后再 `get_note`
4. 任务完成后可按需 `update_note` 把新结论回写原笔记，形成知识沉淀

### 更新既有文档

1. `search_notes` 或 `list_notes` 定位目标笔记 id
2. 先 `get_note` 看现状（`update_note` 未传的字段保持原值，但仍建议确认不会覆盖用户手改内容）
3. `update_note` 只传要改的字段；返回的 `version` 递增，服务端内部已做乐观锁处理

---

## 四、错误处理与排障

| 现象 | 原因 | 处理 |
|---|---|---|
| HTTP 401，body `{code,msg,request_id}` | 令牌缺失/过期/被删 | 让用户到前端重新生成令牌并更新配置 |
| 400 纯文本 `Missing session ID` | 请求未带 `Mcp-Session-Id` | 先 `initialize` 取 SID，后续请求都带上 |
| 顶层 `error.code` = -32602 / -32601 | 工具名不存在 / 方法名不存在 | 核对工具名与 JSON-RPC method 拼写 |
| 工具结果 `isError: true`，`content[0].text` 为中文消息 | 参数或业务错误 | 按消息修正：`title 不能为空`、`标题不能超过200个字符`、`正文超过 64KB 上限`、`目标目录不存在`、`笔记不存在` |
| 脚本输出为空、无报错 | 用了 SSE 解析逻辑（`grep '^data:'`），而真实响应是纯 JSON 被过滤光 | 删除 `data:` 解析直接解析 JSON；排查时先 `curl -s -D -` 打印原始响应 |
| 连接被拒 / 超时 | 地址端口错或网络不通 | 核对 URL（默认 8080）与安全组放行 |
| 搜索结果为空 | 只搜标题 | 改关键词，或按上文"标题搜不到时"降级为列表遍历 |
| 新建目录 `note_count` 一直为 0 | 服务端计数缺陷（见「实测行为与已知缺陷」） | 用 `list_notes?notebook_id=` 实查，不依赖该字段 |

成功与失败结果都在 `result.content[0].text`：成功是业务 JSON，失败是错误文案；`isError` 字段区分两者。

---

## 五、安全约束

- 令牌等同该账号的笔记读写权限，**不得写入代码仓库、日志、聊天记录明文**
- 有效期最长 30 天，到期即失效；长期使用需定期轮换（新建后删除旧的）
- 当前链路为 HTTP 明文，令牌可能被中间网络截获；跨公网传输敏感内容前提醒用户
- 只在用户明确要求时读写其笔记；不要遍历、导出或汇总用户全部笔记内容

# 多模态能力规划 + H5 流式输出问题分析

> 文档日期：2026-12-17
> 范围：① H5 端流式输出缺陷分析与改造；② ASR / OCR / 图片分析多模态能力规划（含 H5 适配）
> 说明：本文所有「现状」结论均来自对当前仓库代码的实读，已标注文件与行号。

---

## 一、结论速览

| 问题 | 结论 | 严重度 |
|---|---|---|
| H5 端流式输出 | **H5 根本没有走流式**：判定条件仅认 `devtools`，H5 一律降级为「一次性返回」；且 H5 平台本身不支持小程序专属的分块 API | 高 |
| 跨包丢字 | 分块按 `\n` 直接 `JSON.parse`，未做跨 chunk 缓冲，包边界与行边界不对齐时会静默丢内容 | 高 |
| 中断能力 | 无「停止生成」按钮、组件卸载不中断请求、无重连 | 中 |
| 多模态 | **完全空白**：无上传接口、无对象存储、无静态文件服务、无 ASR/OCR、前端无选图/录音；LLM 消息仅支持纯文本 | — |

---

## 二、问题一：H5 端流式输出不完善

### 2.1 现状（代码事实）

**前端（唯一聊天页）**：[chatgpt.vue](file:///C:/Users/%E7%BA%A2/AppData/Roaming/Tencent/Marvis/User/oAN1i2fL8anrWx-7zB8MxyTcyMJ4/workspace/conv_19e889bd08e_ea91d57ce634/output/frontend/src/pages/chatgpt/chatgpt.vue)

```js
// 第 265-272 行
const systemInfo = uni.getSystemInfoSync()
const useStream = systemInfo.platform === 'devtools'   // ← 只有微信开发者工具才用流式

if (useStream) {
  await sendStream()       // enableChunked + onChunkReceived
} else {
  await sendNonStream()    // 一次性等完整响应
}
```

流式分支（第 290-353 行）用小程序专属能力：

```js
const requestTask = uni.request({
  url: API_URL, method: 'POST',
  enableChunked: true,                    // ← 小程序专属
  header: { 'Content-Type': 'application/json' },
  data: { stream: true, ... }
})
requestTask.onChunkReceived((res) => {    // ← 小程序专属
  const text = new TextDecoder('utf-8').decode(new Uint8Array(res.data))
  const lines = text.split('\n')          // ← 按行切
  for (const line of lines) {
    const chunk = JSON.parse(line.trim()) // ← 直接解析，无缓冲
    ...
  }
})
```

**后端（流式输出）**：[chat.go](file:///C:/Users/%E7%BA%A2/AppData/Roaming/Tencent/Marvis/User/oAN1i2fL8anrWx-7zB8MxyTcyMJ4/workspace/conv_19e889bd08e_ea91d57ce634/output/backend/controller/chat.go#L250-L323)

```go
// 第 251-262 行
func handleStreamResponse(c *gin.Context, body io.Reader) (int64, int64, int64) {
	c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8") // ← 非标准 SSE
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	...
	flusher, ok := c.Writer.(http.Flusher)
	encoder := json.NewEncoder(c.Writer)   // ← 写 NDJSON（每行一个 JSON 对象）
	...
	encoder.Encode(streamChunk{C: choice.Delta.Content})
	flusher.Flush()                        // ← 每个增量都 flush
}
```

**协议**：后端自定义的「NDJSON 流」（每行一个 JSON，形如 `{"c":"增量"}` / `{"r":"思考增量"}` / `{"done":true}`），**不是标准 SSE**（无 `data:` 前缀、`Content-Type` 不是 `text/event-stream`）。

### 2.2 根因分析

| # | 根因 | 证据 | 影响 |
|---|---|---|---|
| R1 | **H5 被显式排除在流式之外** | [chatgpt.vue 第 266 行](file:///C:/Users/%E7%BA%A2/AppData/Roaming/Tencent/Marvis/User/oAN1i2fL8anrWx-7zB8MxyTcyMJ4/workspace/conv_19e889bd08e_ea91d57ce634/output/frontend/src/pages/chatgpt/chatgpt.vue#L265-L272) `platform === 'devtools'` | H5 用户只能干等全程，**完全没有打字机效果** |
| R2 | **`enableChunked` / `onChunkReceived` 是小程序专属 API**，uni-app H5 端 `uni.request` 底层是 XHR，**没有分块回调** | 第 293、314 行 | 即便把 H5 放进流式分支也收不到 chunk，必须换实现 |
| R3 | **缺少跨 chunk 缓冲**：TCP/HTTP 包边界与 `\n` 行边界不对齐，一个 JSON 可能被切成两半 | 第 318-323 行，解析失败直接 `catch` 吞掉 | **随机丢字**、神态不稳定（正是「不完善」的主要体感来源） |
| R4 | **无中断能力**：无「停止生成」、无 `requestTask.abort()`、无 `onUnmounted` 清理 | 全文无 abort / onUnmounted（[第 101 行](file:///C:/Users/%E7%BA%A2/AppData/Roaming/Tencent/Marvis/User/oAN1i2fL8anrWx-7zB8MxyTcyMJ4/workspace/conv_19e889bd08e_ea91d57ce634/output/frontend/src/pages/chatgpt/chatgpt.vue#L101) 仅引入 `onMounted`） | 用户离开页面后请求仍在跑并计费 |
| R5 | **双重收尾路径**：`success` 回调与 `chunk.done` 都会调 `finishStream()` | 第 303-306、331-334 行 | 当前因 `finishStream` 会清空缓冲而未致重复，但属隐患 |
| R6 | **超时倒挂**：前端非流式 `timeout: 120000`（120s），后端上游 `http.Client{Timeout: 180s}` | 第 362 行 / [chat.go 第 167 行](file:///C:/Users/%E7%BA%A2/AppData/Roaming/Tencent/Marvis/User/oAN1i2fL8anrWx-7zB8MxyTcyMJ4/workspace/conv_19e889bd08e_ea91d57ce634/output/backend/controller/chat.go#L167) | 长回答时前端先超时失败 |
| R7 | **Nginx 侧缓冲**：需 `proxy_buffering off`，否则整包才下发（项目记忆中已记录此坑） | 部署配置 | 反向代理会把增量攒成整包 |

### 2.3 改造方案

**目标**：H5 / 小程序 / 真机**三端统一走真流式**，且不丢字、可中断。

**① 前端：抽出统一的流式客户端 `utils/sse.js`，内部按平台分叉**

```
前端发送层
├── #ifdef H5      → fetch + ReadableStream（浏览器原生，可读增量、可 AbortController 中断）
├── #ifdef MP-*    → uni.request({ enableChunked:true }) + onChunkReceived
└── #ifndef H5|MP  → App 端另作处理（或复用 H5 的 plus.net.XMLHttpRequest）
```

- **H5 走 `fetch` + `res.body.getReader()`**（这是浏览器唯一原生可增量读流的路径；XHR 的 `onprogress` 也可，但 fetch 更干净且天然支持 `AbortSignal`）。
- 统一封装成 `streamChat({ messages, onDelta, onDone, onError, signal })`，页面只消费回调。

**② 前端：引入「分帧缓冲区」（解决 R3 丢字）**

```js
let buffer = ''
function feed(text, onChunk) {
  buffer += text
  let idx
  while ((idx = buffer.indexOf('\n')) >= 0) {
    const line = buffer.slice(0, idx).trim()
    buffer = buffer.slice(idx + 1)
    if (line) onChunk(JSON.parse(line))   // 只在拿到完整行时解析
  }
  // 尾部残片留在 buffer 里，等下一个 chunk 拼上
}
```
> 关键点：**永远不要把「行尾可能被截断」的内容立刻解析**，残片必须留在缓冲区。

**③ 前端：补齐生命周期与交互**
- 发送中显示「停止」按钮 → `AbortController.abort()` / `requestTask.abort()`，并保留已生成的部分内容
- `onUnmounted` / 页面 `onHide` 时中断未完成请求
- 收敛为**单一收尾**（只保留 `done` 事件收尾，`success` 只做兜底判重）
- 前端非流式超时改为 ≥ 后端 180s，或直接统一走流式不再需要该分支

**④ 后端：协议与头部规范化**
- 保持 NDJSON（改动最小、前端已适配），但建议补 `Content-Type: text/event-stream; charset=utf-8` 或至少显式声明并在文档中固化「NDJSON 流协议」
- 补 `Connection: keep-alive`、`X-Accel-Buffering: no`（已有）
- **确认未挂 gzip 压缩中间件**（压缩会破坏 flush 即时性）
- 流式接口移除 `http.Client` 的整体 `Timeout`，改用 `Transport` 分阶段超时（否则 180s 是「总时长」上限，长回答会被整体掐断）

**⑤ 部署：Nginx 明确配置**
```nginx
location /api/v1/ {
    proxy_buffering off;
    proxy_cache off;
    proxy_read_timeout 300s;
    chunked_transfer_encoding on;
    gzip off;               # 或对 /api/v1/ 关闭压缩
}
```

**⑥ 可选增强**：打字机平滑（把「大块增量」按字符节奏渲染，避免一次蹦一大段）。

### 2.4 验收标准

- [ ] H5 / 微信开发者工具 / 真机三端均**逐字**渲染（肉眼可见递增）
- [ ] 连续 20 次长回答（>500 字）**零丢字**：最终文本与后端累计一致
- [ ] 发送中可点「停止」，请求真正中断（服务端日志可见连接断开）
- [ ] 离开页面后无残留请求（额度不再继续消耗）
- [ ] Nginx 反代下依旧逐字（验证 `proxy_buffering off` 生效）

---

## 三、问题二：ASR / OCR / 图片分析多模态能力

### 3.1 现状盘点（全空白）

| 能力 | 现状 | 依据 |
|---|---|---|
| 文件上传接口 | **不存在** | [router.go](file:///C:/Users/%E7%BA%A2/AppData/Roaming/Tencent/Marvis/User/oAN1i2fL8anrWx-7zB8MxyTcyMJ4/workspace/conv_19e889bd08e_ea91d57ce634/output/backend/router/router.go) 无 `multipart` / `FormFile` / `/upload` 路由 |
| 静态文件服务 | **不存在** | 无 `gin.Static` / `StaticFS` |
| 对象存储（OSS/COS/S3） | **不存在** | 全仓库无相关依赖与代码 |
| 图片/音频/文件处理 | **不存在** | 无 `image_url`、`multipart`、base64 图片、`whisper`、`ASR` |
| 前端选图/录音 | **不存在** | 无 `uni.chooseImage` / `uni.chooseMedia` / `uni.getRecorderManager` / `uni.uploadFile` |
| LLM 消息结构 | **仅纯文本** | [chat.go](file:///C:/Users/%E7%BA%A2/AppData/Roaming/Tencent/Marvis/User/oAN1i2fL8anrWx-7zB8MxyTcyMJ4/workspace/conv_19e889bd08e_ea91d57ce634/output/backend/controller/chat.go) `ChatMessage{Role, Content string}`，非 OpenAI 多模态数组 |
| 额度计费 | 仅按 token | [quota.go](file:///C:/Users/%E7%BA%A2/AppData/Roaming/Tencent/Marvis/User/oAN1i2fL8anrWx-7zB8MxyTcyMJ4/workspace/conv_19e889bd08e_ea91d57ce634/output/backend/service/quota.go) 无按次/按图/按音频计费 |

**结论**：多模态需要**从零搭建一条链路**（上传 → 存储 → 识别/理解 → 计入额度 → 回前端），不是简单的接口拼接。

### 3.2 目标与范围

| 能力 | 用户价值 | 技术路径 |
|---|---|---|
| **ASR**（语音转文字） | 语音输入聊天，不用打字 | 录音 → 上传 → ASR 引擎 → 文本填入输入框 |
| **OCR**（图片取字） | 拍潮汕菜单/招牌/古籍 → 提取文字 | 图片 → 上传 → OCR/VLM → 文本 |
| **图片分析** | 发图让「活头仔」看图说话（潮汕风物、茶具、地标） | 图片 → 上传 → **视觉大模型** → 多模态对话 |

### 3.3 关键技术决策

**D1 · 统一媒体资源抽象（先做，所有能力的共同底座）**

- 新增表 `media_asset`：`id / user_key / kind(image|audio) / mime / size / storage_key / url / sha256 / created_at`
- 新增接口 `POST /api/v1/media/upload`（`multipart/form-data`）→ 返回 `{id, url, kind, mime, size}`
- **存储可插拔**：定义 `storage.Provider` 接口（`Put / URL / Delete`）
  - dev：本地磁盘 `backend/storage/media/` + `gin.Static("/media", ...)` 暴露
  - prod：腾讯云 COS（与现有微信生态同厂，可用内网直传、免费额度友好）
- 图片需**压缩/缩略图**（长边 ≤ 1536px）再送模型，控成本也提速度

**D2 · LLM 消息结构升级为 OpenAI 多模态格式（向后兼容）**

```json
{
  "role": "user",
  "content": [
    { "type": "text", "text": "这是啥？" },
    { "type": "image_url", "image_url": { "url": "https://..." } }
  ]
}
```
- Go 侧把 `Content string` 改为 `json.RawMessage`（或自定义 `MarshalJSON`），**字符串与数组两种形态都能接收**，老客户端不受影响。

**D3 · Provider 分层：对话 / 视觉 / 语音 各自独立配置**

| 用途 | 现状 | 规划 |
|---|---|---|
| 文本对话 | DeepSeek（[config.go](file:///C:/Users/%E7%BA%A2/AppData/Roaming/Tencent/Marvis/User/oAN1i2fL8anrWx-7zB8MxyTcyMJ4/workspace/conv_19e889bd08e_ea91d57ce634/output/backend/config/config.go) 已有 `AI_MODEL`/`AI_DEGRADE_MODEL`） | 不动 |
| **视觉（图片分析）** | 无 | 新增 `AI_VISION_BASE_URL` / `AI_VISION_MODEL` / `AI_VISION_API_KEY`（DeepSeek 文本模型不支持读图，需引入 VLM，如通义千问 Qwen-VL / 智谱 GLM-4V / 豆包 Vision） |
| **ASR** | 无 | 新增 `AI_ASR_PROVIDER` / `AI_ASR_API_KEY`（腾讯云 ASR / 阿里 Paraformer / Whisper 兼容端点） |
| **OCR** | 无 | 见 D4 |

- 统一收敛到 `service/ai/` 包下的 `VisionClient`、`ASRClient` 接口，**便于换供应商**。

**D4 · OCR 走 VLM 还是专用 OCR？**

| 方案 | 优点 | 缺点 | 建议 |
|---|---|---|---|
| A. 直接用 VLM 读图 | 零新增依赖，一套模型吃「图片分析 + OCR」 | 小字/复杂排版准确率一般 | **MVP 首选** |
| B. 专用 OCR（腾讯云 OCR / 百度 OCR / 自建 PaddleOCR） | 准确率高、返回坐标结构 | 新增供应商与计费 | 作为可插拔适配器，按需接入 |

**D5 · ASR 的跨端差异是最大坑（详见 3.5）**

- 微信小程序：`uni.getRecorderManager()` 录 mp3/aac → 上传（体验最好）
- H5：**必须**用浏览器 `MediaRecorder`（`uni.getRecorderManager` 在 H5 支持不完整），产出 **webm/opus**，多数 ASR 厂商不直接吃 webm → **需后端 ffmpeg 转码**或前端降级
- 因此 ASR 建议**后端统一收口转码**，前端只负责「录 + 传」

### 3.4 计划表

| 阶段 | 任务 | 主要改动 | 验收标准 |
|---|---|---|---|
| **P0 基建** | 媒体上传与存储 | 新增 `media_asset` 模型/迁移；`POST /media/upload`；`storage.Provider`（本地+COS）；`gin.Static`；[.env.example](file:///C:/Users/%E7%BA%A2/AppData/Roaming/Tencent/Marvis/User/oAN1i2fL8anrWx-7zB8MxyTcyMJ4/workspace/conv_19e889bd08e_ea91d57ce634/output/backend/.env.example) 新增存储配置 | 前端能选图上传并拿回可访问 URL；越权访问被拒 |
| **P0 基建** | 前端媒体适配层 | 新增 `utils/media.js`（`#ifdef H5` / `MP` 分叉：选图、录音、上传） | H5 与小程序均可选图/录音并上传成功 |
| **P0 基建** | 消息结构多模态化 | `ChatMessage.Content` 支持数组；后端透传不改协议 | 老接口回归通过；新格式可带图 |
| **P1 图片** | 图片分析（VLM 对话） | 新增 `service/ai/vision.go`；`/chat` 支持 `image_url`；聊天页加「+ 图片」 | 发图后能围绕图片连续对话 |
| **P1 图片** | OCR 取字 | 复用视觉链路，新增「取字」意图；结果可一键复制/回填输入框 | 菜单/招牌图片文字识别可用 |
| **P1 图片** | 成本与额度接入 | 新增 `AI_PRICE_VISION_*`；图片 token 计入 `token_usage`；`ai_call_log.scene` 加 `vision`/`ocr` | 后台「AI 用量」可见图片调用成本 |
| **P2 语音** | ASR 链路 | 新增 `service/ai/asr.go`；后端 ffmpeg 转码；`POST /media/asr` | 录音 → 文本填入输入框，60s 内可用 |
| **P2 语音** | 计费与限流 | `AI_PRICE_ASR_PER_MIN`；时长上限与频率限制 | 超限被拦截且有明确提示 |
| **P3 整合** | 多模态对话体验 | 输入区统一：文字 / 图片 / 语音；附件预览与删除 | 三种输入混合使用流畅 |
| **P3 整合** | 后台可视化 | 「AI 用量」页增加多模态维度（类型、次数、成本） | 可按 scene 筛选统计 |
| **P3 整合** | 内容安全 | 接入微信 `mediaCheckAsync` / 文本 `msgSecCheck`；图片白名单校验 | 违规内容被阻断 |

### 3.5 H5 适配矩阵（重点）

| 能力 | H5 | 微信小程序 | 适配要点 |
|---|---|---|---|
| 选图 | `uni.chooseImage`（H5 可用） | `uni.chooseMedia` | 统一封装，H5 需注意 `file` 对象转 `FormData` |
| 拍照 | H5 走 `<input capture>`（仅移动端浏览器） | 原生相机 | 权限提示文案区分 |
| 录音 | **`MediaRecorder` API**：需 **HTTPS**（`localhost` 例外）+ 用户授权；产出 **webm/opus** | `uni.getRecorderManager()`；产出 mp3/aac | **H5 必须后端转码**；需处理「用户拒绝授权」与「非安全上下文不可用」 |
| 上传 | `uni.uploadFile`（H5 底层 XHR + FormData） | 同 API | 进度回调在 H5 可用 |
| 流式渲染 | **改造后走 `fetch` + ReadableStream** | `enableChunked` + `onChunkReceived` | 见第二章 |
| 长按录音 UI | 需自绘（`touchstart/touchend`） | 同 | 端上事件模型有差异，需实测 |

> **风险提示**：H5 录音受浏览器安全上下文限制，**生产必须 HTTPS**（当前部署已用 Nginx，需确认证书覆盖）。

### 3.6 成本与额度

- 图片：送模型前压缩（长边 ≤1536），按**图片 token** 计入 `token_usage`；或粗粒度按「次」计费
- 语音：按**音频时长**计费（`AI_PRICE_ASR_PER_MIN`）
- 新增限额：`AI_IMAGE_MAX_MB`、`AI_AUDIO_MAX_SEC`、`AI_MEDIA_RATE_LIMIT_PER_MIN`
- 建议策略：**游客禁用多模态**（或极低额度），登录用户给基础额度，防止被刷成本

### 3.7 安全与合规

| 项 | 措施 |
|---|---|
| 文件类型 | 扩展名白名单 + **magic number 校验**（防伪造扩展名） |
| 大小/时长 | 图片 ≤ 5MB、音频 ≤ 60s（前后端双重校验） |
| 频率 | 复用现有 `RateLimit` 中间件，单独给媒体接口更严的阈值 |
| 越权 | `media_asset` 绑定 `user_key`；下载走鉴权或**签名 URL** |
| 内容安全 | 小程序需接 `mediaCheckAsync`（图片）/ `msgSecCheck`（文本），否则有下架风险 |
| 密钥 | 视觉/ASR 的新 Key 一律进 `.env.production`，**不入库、不入 git** |

### 3.8 风险与备选

| 风险 | 影响 | 备选 |
|---|---|---|
| DeepSeek 无视觉能力 | 图片分析必须换模型 | 引入 VLM 供应商；或先只做 OCR 不做「看图对话」 |
| H5 webm 转码 | 后端需装 ffmpeg | 前端在支持的浏览器改录 wav；或接支持 webm 的 ASR |
| 对象存储成本/备案 | 生产存储需选型 | MVP 先用本地磁盘 + Nginx 静态，跑通再迁 COS |
| 多模态成本不可控 | 预算被刷爆 | 硬限额 + 游客禁用 + 图片压缩 + 按次计费 |

---

## 四、依赖与实施顺序

```
P0 基建（上传+存储+媒体适配层+消息多模态化）
        │
        ├──► P1 图片（图片分析 / OCR）  ← 只依赖 P0 + 一个 VLM Key
        │
        └──► P2 语音（ASR）             ← 依赖 P0 + ffmpeg + 一个 ASR Key
                     │
                     └──► P3 整合（统一输入区 / 后台可视化 / 内容安全）

并行线：H5 流式改造（第二章）—— 与多模态无强依赖，建议**优先做**，
        因为它是多模态「实时反馈」体验的前置条件（如 ASR 结果流式回填）。
```

**建议实施顺序**：`H5 流式改造` → `P0 基建` → `P1 图片` → `P2 语音` → `P3 整合`。

---

## 五、待你决策的问题

1. **视觉模型选型**：通义 Qwen-VL / 智谱 GLM-4V / 豆包 Vision，选哪家？（影响 Key、计费与接入代码）
2. **ASR 选型**：腾讯云 ASR（与微信同厂、有免费额度）/ 阿里 Paraformer / Whisper 兼容端点？
3. **OCR 路线**：MVP 直接用 VLM 读图（省事），还是一上来就接专用 OCR（更准）？
4. **对象存储**：MVP 先用服务器本地磁盘 + Nginx 静态，还是一开始就上 COS？
5. **游客权限**：多模态是否对游客开放？（建议：不开放）
6. **H5 录音降级**：若浏览器不支持 `MediaRecorder`，是直接置灰语音入口，还是提示改用小程序？

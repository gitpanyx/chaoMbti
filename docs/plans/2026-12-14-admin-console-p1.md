# PC 端管理后台 P1 实施计划（内容配置化）

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development（本会话逐任务执行）.

**Goal:** 把现在硬编码在 Go 代码 / `ip.config.json` 里的四类内容搬到数据库，并在 PC 管理后台做成可视化编辑：**AI 提示词**、**AI 性格 / 标签**、**测评题库**、**话题 / 人设文案**。后端 AI 逻辑改为从数据库读取（带内存缓存，写入后自动刷新），默认种子与现状完全一致。

**Architecture:** 新增 4 张内容表（`personality_labels` / `assessment_questions` / `ip_topics` / `prompt_blocks`），启动时用现有硬编码值做种子。新增 `service/ipconfig.go` 提供内存缓存与 `Reload()`；提示词构建从 `config` 迁到 `service`（`config` 不能反向依赖 `database`）。管理接口写库后调用 `Reload()`，前端 4 个模块替换现有「开发中」占位。

**Tech Stack:** Go 1.25 / Gin / GORM / MySQL；uni-app(Vue3) / Vite / H5（PC）。

---

## 一、范围（P1）

**做：**
- 4 张内容表 + 种子（值 = 现状硬编码，保证行为不变）
- 后端从 DB 读取内容（内存缓存 + `Reload()`）
- 提示词构建改用缓存数据（`service/prompt.go`）
- 管理接口：内容 CRUD（新权限点 `content:manage`）
- 前端 4 个模块：AI 提示词、AI 性格 / 标签、测评题库、话题 / 人设文案（由「开发中」转正）

**不做（P2）：**
- C 端测评页（`mbti.vue`）题库/算分改为运行时拉取（当前算分依赖题目下标，改造风险高，单列 P2）
- 额度策略、测评/合盘记录管理、接口管理 PC 版
- 多语言 / 版本历史 / 灰度

**生效范围说明（诚实告知）：**
- **AI 性格 / 标签**：C 端图鉴、合盘、AI 解读均已走接口 → 改库后**立即生效**。
- **话题 / 人设文案**：C 端话题列表走 `/api/v1/personality/topics` → 改库后**立即生效**；`ip.config.json` 里被前端 `@ip` 在**构建期**引用的界面文案（slogan/placeholder 等）本轮不迁（P2）。
- **AI 提示词**：直接驱动后端 AI 系统提示词 → 改库后**立即生效**。
- **测评题库**：驱动后端 AI 解读提示词中引用的题目/选项；C 端测评页展示与算分本轮不动（P2）。

## 二、新权限点

| key | 名称 | 域 |
|---|---|---|
| `content:manage` | 内容配置管理 | 内容 |

- 加入 `service.PermissionCatalog`；内置 `ops` 角色追加该权限；`super` 恒有。

## 三、数据模型

1. `personality_labels`：`id, label_key(uniq), name, description, scene, traits, advice, sort, created_at, updated_at`
2. `assessment_questions`：`id, seq(uniq), question, option_a, option_b, created_at, updated_at`
3. `ip_topics`：`id, topic_key(uniq), name, description, intro, placeholder, greeting, sort, created_at, updated_at`
4. `prompt_blocks`：`id, block_key(uniq), name, description, content(text), updated_at`

`prompt_blocks` 种子键：`persona_intro`、`persona_background`、`culture_knowledge_personality`、`personality_rules`、`culture_knowledge_topic`、`topic_rules`（`topic_rules` 内用 `{{persona}}` 占位符，构建时替换为 `ip.config.json` 的 persona.name）。

## 四、接口契约（统一响应 `{code,msg,data}`，均需 `content:manage`）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/v1/admin/prompts` | 提示词片段列表 |
| PUT | `/api/v1/admin/prompts/:id` | 更新片段内容 |
| GET | `/api/v1/admin/personality-labels` | 标签列表 |
| POST/PUT/DELETE | `/api/v1/admin/personality-labels[/:id]` | 标签增改删 |
| GET | `/api/v1/admin/questions` | 题目列表 |
| POST/PUT/DELETE | `/api/v1/admin/questions[/:id]` | 题目增改删 |
| GET | `/api/v1/admin/topics` | 话题列表 |
| POST/PUT/DELETE | `/api/v1/admin/topics[/:id]` | 话题增改删 |

所有写操作成功后调用 `service.ReloadIPConfig()`。

---

## Task 1：模型 + 迁移 + 种子

**Files:**
- Create: `backend/model/personality_label.go` / `assessment_question.go` / `ip_topic.go` / `prompt_block.go`
- Create: `backend/config/defaults.go`（导出默认内容，供种子使用）
- Modify: `backend/database/mysql.go`

**Step 1:** 四个 GORM 模型（字段同「三、数据模型」，`label_key`/`topic_key`/`seq`/`block_key` 加 `uniqueIndex`）。
**Step 2:** `config/defaults.go` 导出：`DefaultPersonalityLabels()`、`DefaultQuestions()`、`DefaultTopics()`、`DefaultPromptBlocks()`（内容取自 `prompts.go` / `IP()`，排序取自 `relation.go` 的 order）。
**Step 3:** `database.Init` 的 `AutoMigrate(...)` 追加 4 个模型；新增 `seedIPContent()`（仅当对应表为空时插入）。
**Step 4:** `go build ./...` exit 0。

---

## Task 2：内容缓存服务

**Files:**
- Create: `backend/service/ipconfig.go`

**Step 1:** 定义缓存结构 `IPContent{ Labels []model.PersonalityLabel; LabelMap map[string]model.PersonalityLabel; Questions []model.AssessmentQuestion; Topics []model.IPTopic; Blocks map[string]string }`。
**Step 2:** `LoadIPConfig()`（启动/写入后调用，从 DB 读；表为空则回退 `config` 默认值）、`ReloadIPConfig()`、`IPContentSnapshot()` 读取器。
**Step 3:** 并发安全：`sync.RWMutex`。
**Step 4:** 在 `database.Init` 末尾或 `main` 中调用 `service.LoadIPConfig()`（注意：service 依赖 database，需在 DB 就绪后调用）。
**Step 5:** `go build ./...`。

---

## Task 3：提示词构建迁到 service

**Files:**
- Create: `backend/service/prompt.go`
- Modify: `backend/config/prompts.go`（保留类型 `PersonalityAnswer` / `PersonalityLabelInfo`；移除构建函数或改为薄封装）

**Step 1:** `service.BuildPersonalitySystemPrompt(label string, answers []config.PersonalityAnswer, scores map[string]int) string`：persona_intro + persona_background + 标签信息（来自缓存）+ 答题数据（题目/选项来自缓存）+ 分数 top5 + culture_knowledge_personality + personality_rules。
**Step 2:** `service.BuildTopicSystemPrompt(topic string) string`：persona + 话题（来自缓存）+ culture_knowledge_topic + topic_rules（`{{persona}}` 替换）。
**Step 3:** `controller/personality.go` 改为调用 `service.BuildXxx`。
**Step 4:** `go build ./...`。

---

## Task 4：打通其余消费者

**Files:**
- Modify: `backend/controller/relation.go`（`GetLabels` / `labelName` 读缓存）
- Modify: `backend/controller/assessment.go`（`topScores` 标签名读缓存）
- Modify: `backend/controller/personality.go`（`GetTopics` 读缓存）

**Step 1:** 上述函数改用 `service.IPContentSnapshot()`；`relation.go` 的 `labelAxis` 保持不变（维度坐标属于算法常量，不在本轮配置范围）。
**Step 2:** `go build ./...` + `go test ./...` 全 PASS。

---

## Task 5：内容管理接口 + 路由

**Files:**
- Create: `backend/controller/admin_content.go`
- Modify: `backend/service/permission.go`（新增 `content:manage`）
- Modify: `backend/database/mysql.go`（`ops` 角色权限追加 `content:manage`）
- Modify: `backend/router/router.go`

**Step 1:** 实现 4 组 CRUD（列表/新建/更新/删除），写入后 `service.ReloadIPConfig()`；删除标签/题目/话题时校验存在性。
**Step 2:** 路由挂 `middleware.RequirePermission("content:manage")`。
**Step 3:** `go test ./...`。

---

## Task 6：前端 4 个模块

**Files:**
- Create: `frontend/src/pages/admin-console/modules/PromptsModule.vue`（片段列表 + 内容多行编辑）
- Create: `frontend/src/pages/admin-console/modules/PersonalityModule.vue`（标签表格 + 弹层编辑）
- Create: `frontend/src/pages/admin-console/modules/QuestionsModule.vue`（题目表格 + 弹层编辑）
- Create: `frontend/src/pages/admin-console/modules/TopicsModule.vue`（话题表格 + 弹层编辑）
- Modify: `frontend/src/utils/adminGuard.js`（4 项由 `soon: true` 改为 `perm: 'content:manage'`）
- Modify: `frontend/src/pages/admin-console/index.vue`（注册 4 个组件）

**Step 1:** 按 `RolesModule.vue` 的 PC 表格 + 弹层风格实现。
**Step 2:** 无权限时不渲染菜单（`visibleMenu` 已按 `perm` 过滤）。
**Step 3:** `npm run build:h5` → `Build complete`。

---

## Task 7：端到端验收

**Step 1:** 后端 `gofmt -l .; go build ./...; go test ./...` 无输出 / exit 0。
**Step 2:** 前端 `npm run build:h5` → `Build complete`。
**Step 3:** 冒烟：
- 超管登录 → 侧栏「AI 提示词 / AI 性格·标签 / 测评题库 / 话题·人设文案」不再显示「开发中」。
- 改一个标签描述 → `GET /api/v1/personality/labels` 立即反映。
- 改提示词片段 → 触发一次 AI 解读，确认提示词生效（日志/返回）。
- `viewer` 角色登录 → 上述 4 项不可见；直接请求列表接口 → 403。

---

## 五、验收清单
- [ ] 4 张表迁移成功且种子与现状一致（默认行为不变）
- [ ] AI 性格/标签、话题改动经公开接口即时生效
- [ ] AI 提示词片段改动即时作用于后端 Prompt 构建
- [ ] 内容接口全部受 `content:manage` 保护，无权限 403
- [ ] `go test ./...` 与 `npm run build:h5` 均通过
- [ ] 无新增前端运行时依赖

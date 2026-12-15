# chaoMbti · 懂年轻人的潮汕 AI 小程序

一个以潮汕文化为主题的 AI 小程序：做潮汕人格测评、看人格图鉴、和「活头仔」聊天、玩人格合盘。
前端一套代码可编译 **H5** 与**微信小程序**；后端为 Go 服务，附带一套 **PC 管理后台**。

- 当前版本：**1.0.4**（见 [VERSION](./VERSION)）
- 当前 IP 人设：**活头仔**
- 人格体系：**10 类自定义潮汕 MBTI 人格**（咸涩佬、大炮嘴、大柴、猴囝心性、大细目、阴心人、大头好脸、怂仔、精钻仔、硬虎）

---

## 技术栈

| 层 | 选型 |
|---|---|
| 前端 | uni-app（Vue 3 + Vite + Pinia），H5 / 微信小程序双端 |
| 后端 | Go 1.25 + Gin + GORM |
| 数据库 | MySQL 8 |
| AI | DeepSeek（chat / 人格解读，SSE 流式） |
| 部署 | Nginx + systemd + 一键脚本 `deploy.ps1` |

---

## 功能概览

### C 端（小程序 / H5）
- **潮汕人格测评**：A/B/C 三选项，主标签(+3)/次标签(+1)/次次标签(+1) 三层权重
- **人格图鉴 / 话题**：人格标签元信息、活头仔话题列表
- **AI 聊天**：流式（SSE）输出，按登录身份或 IP 兜底限额
- **人格合盘**：两人人格关系解读
- **我的 / 茶铺**：个人档案、测评历史
- **开发者模式**：仅当以管理员身份登录后才出现（走后端 `dev:access` 权威校验）

### 管理后台（PC，独立会话）
Dashboard · 用户 · 管理员 · 角色权限 · 内容配置（人格标签 / 题库 / 话题 / 提示词）· AI 评测台 · AI 用量与成本观测 · 额度策略 · 测评/合盘记录 · 接口管理

---

## 目录结构

```
output/
├── backend/                  # Go 后端
│   ├── main.go               # 入口：加载 env → 初始化 DB → 载入内容缓存 → 注册路由
│   ├── config/               # 配置加载；ip.config.json（IP 人设单一源）+ go:embed
│   ├── controller/           # 控制器（C 端 / admin_* 后台）
│   ├── middleware/           # CORS / Auth / RequireAdmin / RBAC / RateLimit
│   ├── model/                # GORM 模型
│   ├── database/             # 连接、AutoMigrate、种子数据
│   ├── service/              # 提示词、额度、评测、指标、IP 内容缓存
│   ├── router/router.go      # 路由集中注册
│   └── .env.example          # 环境变量模板（复制为 .env.development）
├── frontend/                 # uni-app 前端
│   └── src/
│       ├── pages/            # 页面（含 admin-login / admin-console 后台）
│       ├── stores/           # Pinia（auth / app）
│       └── utils/            # request / auth / quota / adminRequest / adminGuard
├── sql/init.sql              # 建库建表参考
├── deploy.ps1                # 一键部署（预检→打包→上传→替换→冒烟→回滚）
├── VERSION                   # 版本号（与 package.json 强一致）
├── API.md                    # 接口文档
└── docs/plans/               # 设计/迭代文档
```

---

## 核心设计

**1. 双身份域物理隔离**
管理员与 C 端用户**分表**（`admins` / `users`），且**令牌域分离**：管理员 JWT 仅含 `admin_id`，**不含 `user_id`**，配合 `RequireAdmin` 中间件实现鉴权物理隔离。前端用两个独立存储键：C 端 `token`、管理端 `admin_token`。

**2. 内容配置「数据库 + 内存快照」**
人格标签、题库、话题、提示词片段持久化在数据库，启动时载入内存（RWMutex 快照），后台写操作后通过 `ReloadIPConfig()` 即时生效。**UI 静态文案**保留在 `backend/config/ip.config.json`，由前端通过别名 `@ip` 复用同一份文件，避免双份维护。

**3. 成本与额度控制**
用量过多触发模型降级，自动触发触发限流拦截；AI 对话限制条数。额度策略在线可配、保存即生效。

**4. AI 评测**
先跑**零成本规则断言**，仅对通过用例做 LLM 抽样裁判（默认 10%，上限 30 条），每日设置上限；结果表记录生成/裁判的完整请求与原始返回以便追溯。

---

## 快速开始

### 后端

```powershell
cd backend
copy .env.example .env.development   # 按需填写 DB / JWT / 管理员 / 微信 / DeepSeek
go run .
```

默认监听 `:8080`，启动日志出现 `Database connected & migrated successfully` 即就绪。

> **说明**：`APP_ENV` 决定加载哪个 env 文件（`development` → `.env.development`，`production` → `.env.production`），未设置按 `development` 处理；系统环境变量优先级高于文件。

### 前端

```powershell
cd frontend
npm install
npm run dev:h5          # 本地 H5（浏览器）
npm run dev:mp-weixin   # 微信小程序（用开发者工具打开 dist/dev/mp-weixin）
npm run build:h5        # 生产构建 H5
```

真机调试的局域网地址走 `VITE_DEV_LAN_URL` 注入，**不要硬编码个人局域网 IP**。

---

## 环境变量

| 变量 | 说明 |
|---|---|
| `APP_ENV` | 运行环境：`development`（默认）/ `production` |
| `SERVER_PORT` | 监听端口，默认 `:8080` |
| `DB_HOST` / `DB_PORT` / `DB_USER` / `DB_PASSWORD` / `DB_NAME` | MySQL 连接 |
| `JWT_SECRET` | JWT 签名密钥（生产必须为随机强密钥） |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` | 首个管理员，**仅当 `admins` 表为空时**创建 |
| `WX_APPID` / `WX_SECRET` | 微信小程序凭据 |
| `DEEPSEEK_API_KEY` | DeepSeek Key |
| `AI_MODEL` / `AI_DEGRADE_MODEL` | 主模型 / 降级模型 |
| `AI_DAILY_BUDGET_YUAN` / `AI_DEGRADE_RATIO` | 日预算与降级阈值 |
| `AI_RATE_LIMIT_PER_MIN` | 每分钟限流 |
| `AI_*_TOKENS` / `AI_HISTORY_LIMIT` / `AI_PRICE_*` | Token 上限、历史条数、单价 |

完整清单见 [backend/.env.example](./backend/.env.example)。

---

## 数据库

- 库名默认 `mini_app`，表结构由 GORM `AutoMigrate` 自动创建，首启会写入种子数据（看板、接口定义、角色、管理员、内容配置、额度策略）。
- **本地开发**：直连 `127.0.0.1:3306`。
- **访问生产库**：生产 MySQL 仅监听回环地址，需先建 SSH 隧道，再以 `<db_user>` 连接：

```powershell
# 1) 建隧道（本地 3307 → 远程 3306）
ssh -N -L 3307:127.0.0.1:3306 <ssh_user>@<server_ip>

# 2) 另一终端连接（务必带 -P 3307，否则会落到本地 3306）
mysql -h 127.0.0.1 -P 3307 -u <db_user> -p mini_app
```

> 生产 MySQL 仅在服务器本机回环地址可达，直连公网 3306 会失败；务必显式指定隧道端口 `-P 3307`。

---

## 部署

一键脚本在项目根目录执行：

```powershell
$env:DEPLOY_SERVER_IP = '<server_ip>'
$env:DEPLOY_SSH_USER  = '<ssh_user>'    # 未设置时默认 root
.\deploy.ps1
```

流程：本地预检（gofmt / go build / 前端 build:h5）→ 线上预检 → 交叉编译 `linux/amd64` + H5 打包 → scp 上传 → 校验 sha256 后原子替换 → 冒烟测试（失败自动回滚）→ 版本号 +1。
常用参数：`-CheckOnly`（只验证打包）、`-SkipWeb`（只发后端）、`-Version 1.2.0`（指定版本）。

---

## 接口速查

统一前缀 `/api/v1`，响应统一 `{ code, msg, data }`（`code=0` 为成功）。完整文档见 [API.md](./API.md)。

| 类别 | 端点示例 |
|---|---|
| 登录 | `POST /wx-login`、`POST /guest-login` |
| 内容 | `GET /personality/labels`、`GET /personality/topics` |
| 测评 | `POST /mbti/test`、`POST /assessment`、`GET /assessment/list` |
| AI | `POST /chat`、`POST /personality/chat`（SSE）、`GET /quota` |
| 合盘 | `POST /relation`、`GET /relation/list` |
| 后台登录 | `POST /admin/login` |
| 后台管理 | `GET /admin/me`、`/admin/users`、`/admin/metrics/*`、`/admin/eval/*`、`/admin/quota/*` 等（需 `admin_token` + 权限） |

---

## 安全约束

- 生产敏感信息（JWT Secret、API Key、DB 密码、微信 Secret）一律由 `.env.production` 管理，**严格排除在版本控制外**。
- 管理员 JWT **不得包含 `user_id`**；后台接口一律经 `RequireAdmin` + 细分权限校验。
- **公开仓库脱敏**：不得硬编码服务器公网 IP、root 用户名、邮箱或真实手机号；部署参数只能从 `DEPLOY_SERVER_IP` / `DEPLOY_SSH_USER` 读取。
- 提交前需做敏感信息审查（密码 / Key / Token / Secret / 服务器 IP），确认后再提交。

---

## 相关文档

- [API.md](./API.md) — 接口定义
- [docs/plans/](./docs/plans/) — 管理后台设计（MVP / P0 / P1）
- [sql/init.sql](./sql/init.sql) — 建库建表参考
- [deploy.ps1](./deploy.ps1) — 部署脚本

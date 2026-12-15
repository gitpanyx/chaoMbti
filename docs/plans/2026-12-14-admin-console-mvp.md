# 管理后台 MVP 实施计划

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 在现有技术栈内，为潮汕人格小程序新增一个 Web 端管理后台最小可用版：管理员独立登录、用户管理、AI 用量明细。

**Architecture:** 后端复用 Gin + GORM + MySQL + JWT：新增与 C 端 `users` 完全隔离的 `admins` 表，管理员用 bcrypt 校验密码、签发独立 claim 的 JWT，并新增 `RequireAdmin` 中间件保护 `/api/v1/admin/*` 管理接口。前端复用现有 uni-app 工程（仅 H5），新增管理员登录页与后台页，使用独立 token 存储键，与 C 端 token 物理隔离。

**Tech Stack:** Go 1.25 / Gin / GORM / MySQL / golang-jwt v5 / golang.org/x/crypto(bcrypt)；uni-app(Vue3) / Vite / H5。

---

## 一、范围（MVP）

**做：**
- 管理员独立账号 + 登录（bcrypt + 独立 JWT + 登录限流）
- `RequireAdmin` 鉴权中间件
- 用户管理：分页、关键词搜索（昵称/手机号）、查看详情
- AI 用量明细：按用户汇总（谁用了多少次、多少 token、多少钱）、明细记录、按天趋势

**不做（YAGNI，后续迭代）：**
- 概览 Dashboard、测评/合盘记录管理、系统运维迁入、接口管理迁入
- 多角色/RBAC、管理员自助注册、操作审计表、前端 i18n

## 二、数据结构

新增表 `admins`（与 `users` 无关）：

| 字段 | 类型 | 说明 |
|---|---|---|
| id | uint PK | |
| username | varchar(64) unique | 登录名 |
| password_hash | varchar(100) | bcrypt 哈希（json 序列化排除） |
| nickname | varchar(64) | 显示名 |
| status | int default 1 | 1=启用 0=停用 |
| last_login_at | datetime null | 最近登录 |
| created_at / updated_at | datetime | |

复用已有 `token_usage` 表（`user_key` 形如 `u:1` / `ip:1.2.3.4`、`date`、tokens、`cost_yuan`、`requests`）做 AI 用量统计。

## 三、接口契约（统一响应 `{code,msg,data}`）

| 方法 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| POST | `/api/v1/admin/login` | 公开 + 限流 | 管理员登录，返回 `data.token`、`data.admin` |
| GET | `/api/v1/admin/me` | Admin | 当前管理员信息 |
| GET | `/api/v1/admin/users?page=&size=&keyword=` | Admin | 用户分页列表 |
| GET | `/api/v1/admin/users/:id` | Admin | 用户详情（含测评/合盘计数） |
| GET | `/api/v1/admin/usage/summary?from=&to=` | Admin | 按用户汇总（花费倒排） |
| GET | `/api/v1/admin/usage/records?page=&size=&from=&to=&user_key=` | Admin | 用量明细行 |
| GET | `/api/v1/admin/usage/trend?days=7` | Admin | 按天趋势 |

## 四、安全设计

- 密码：`bcrypt` cost 12，落库仅存哈希；登录失败统一文案，不暴露账号是否存在。
- Token：管理员 JWT 带 `admin_id` + `role=admin` + `aud=admin`，有效期 2h；**不含 `user_id`**，因此无法冒充 C 端用户。
- 鉴权：`Auth` 中间件补充提取 `admin_id`；`RequireAdmin` 校验 `role=="admin"` 且 `admin_id` 存在，否则 403。
- 隔离：前端管理员 token 存独立键 `admin_token`，与 C 端 token 互不读取。
- 限流：登录接口挂现有 `middleware.RateLimit(5)`。
- 密钥/账号：`ADMIN_USERNAME`、`ADMIN_PASSWORD` 仅通过环境变量注入，不入库不入仓。

---

## Task 0：准备分支与环境

**Files:**
- Modify: `backend/.env.development`（本地，不入库）

**Step 1: 建功能分支**
```bash
git checkout -b feat/admin-console
```

**Step 2: 本地加入管理员种子环境变量**（写入 `backend/.env.development`，勿提交）
```
ADMIN_USERNAME=admin
ADMIN_PASSWORD=ChangeMe_123456
```

**Step 3: 确认 .env 已被忽略**
Run: `git check-ignore backend/.env.development`
Expected: 输出该路径（表示已忽略）。

---

## Task 1：Admin 模型 + 迁移 + 种子

**Files:**
- Create: `backend/model/admin.go`
- Modify: `backend/database/mysql.go`

**Step 1: 新建模型** `backend/model/admin.go`
```go
// Package model 后台管理员账号模型定义
package model

import "time"

// Admin 后台管理员账号（与 C 端 users 表完全隔离）
type Admin struct {
	ID           uint       `gorm:"primarykey" json:"id"`
	Username     string     `gorm:"size:64;uniqueIndex;not null" json:"username"`
	PasswordHash string     `gorm:"size:100;not null" json:"-"`
	Nickname     string     `gorm:"size:64" json:"nickname"`
	Status       int        `gorm:"default:1" json:"status"` // 1=启用 0=停用
	LastLoginAt  *time.Time `json:"last_login_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
```

**Step 2: 加入迁移与种子** `backend/database/mysql.go`
- 顶部 import 增加 `"os"` 与 `"golang.org/x/crypto/bcrypt"`。
- 在 `AutoMigrate(...)` 参数列表中追加 `&model.Admin{}`。
- 在 `seedApiDefinitions()` 之后调用 `seedAdmin()`，并新增函数：
```go
// seedAdmin 首次启动时按环境变量创建一个默认管理员（仅当 admins 表为空）
func seedAdmin() {
	var count int64
	DB.Model(&model.Admin{}).Count(&count)
	if count > 0 {
		return
	}
	username := os.Getenv("ADMIN_USERNAME")
	password := os.Getenv("ADMIN_PASSWORD")
	if username == "" || password == "" {
		log.Println("未设置 ADMIN_USERNAME / ADMIN_PASSWORD，跳过管理员种子创建")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		log.Printf("管理员密码哈希失败: %v", err)
		return
	}
	if err := DB.Create(&model.Admin{Username: username, PasswordHash: string(hash), Nickname: "超级管理员", Status: 1}).Error; err != nil {
		log.Printf("管理员种子创建失败: %v", err)
		return
	}
	log.Printf("已创建默认管理员: %s", username)
}
```

**Step 3: 拉依赖并编译**
Run: `go mod tidy; go build ./...`
Expected: 无输出、exit 0（`golang.org/x/crypto` 变为直接依赖）。

**Step 4: Commit**
```bash
git add backend/model/admin.go backend/database/mysql.go backend/go.mod backend/go.sum
git commit -m "feat(admin): 新增管理员模型、迁移与种子"
```

---

## Task 2：管理员登录接口（含单元测试）

**Files:**
- Create: `backend/controller/admin_auth.go`
- Test: `backend/controller/admin_auth_test.go`

**Step 1: 先写失败的测试** `backend/controller/admin_auth_test.go`
```go
package controller

import (
	"os"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestSignAdminToken(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	tokenStr, err := signAdminToken(7)
	if err != nil {
		t.Fatalf("签发失败: %v", err)
	}

	claims := jwt.MapClaims{}
	_, err = jwt.ParseWithClaims(tokenStr, claims, func(tk *jwt.Token) (interface{}, error) {
		return []byte("test-secret"), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if claims["role"] != "admin" {
		t.Fatalf("role 应为 admin，实际 %v", claims["role"])
	}
	if claims["admin_id"].(float64) != 7 {
		t.Fatalf("admin_id 应为 7，实际 %v", claims["admin_id"])
	}
	if _, ok := claims["user_id"]; ok {
		t.Fatalf("管理员 token 不应包含 user_id")
	}
}
```

**Step 2: 运行确认失败**
Run: `go test ./controller/ -run TestSignAdminToken -v`
Expected: FAIL（`undefined: signAdminToken`）。

**Step 3: 实现** `backend/controller/admin_auth.go`
```go
// Package controller 管理后台：管理员登录与身份查询
package controller

import (
	"net/http"
	"os"
	"time"

	"mini-app-backend/database"
	"mini-app-backend/model"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type adminLoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AdminLogin 管理员登录：bcrypt 校验通过后签发管理员专用 JWT
func AdminLogin(c *gin.Context) {
	var req adminLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}

	var admin model.Admin
	if err := database.DB.Where("username = ?", req.Username).First(&admin).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "账号或密码错误"})
		return
	}
	if admin.Status != 1 {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "账号已停用"})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "账号或密码错误"})
		return
	}

	token, err := signAdminToken(admin.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "Token 签发失败"})
		return
	}

	now := time.Now()
	database.DB.Model(&admin).Update("last_login_at", now)

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "登录成功",
		"data": gin.H{
			"token": token,
			"admin": gin.H{"id": admin.ID, "username": admin.Username, "nickname": admin.Nickname},
		},
	})
}

// signAdminToken 签发管理员专用 JWT（独立 claim，不含 user_id，与 C 端 token 不通用）
func signAdminToken(adminID uint) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "mini-app-secret-key"
	}
	claims := jwt.MapClaims{
		"admin_id": adminID,
		"role":     "admin",
		"aud":      "admin",
		"exp":      time.Now().Add(2 * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// AdminMe 返回当前登录管理员信息
func AdminMe(c *gin.Context) {
	v, ok := c.Get("admin_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	id, _ := v.(uint)
	var admin model.Admin
	if err := database.DB.First(&admin, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "管理员不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"id": admin.ID, "username": admin.Username, "nickname": admin.Nickname,
	}})
}
```

**Step 4: 运行测试确认通过**
Run: `go test ./controller/ -run TestSignAdminToken -v`
Expected: PASS。

**Step 5: Commit**
```bash
git add backend/controller/admin_auth.go backend/controller/admin_auth_test.go
git commit -m "feat(admin): 管理员登录接口与独立 JWT 签发"
```

---

## Task 3：`RequireAdmin` 中间件（含单元测试）

**Files:**
- Modify: `backend/middleware/cors.go`
- Create: `backend/middleware/admin.go`
- Test: `backend/middleware/admin_test.go`

**Step 1: 先写失败的测试** `backend/middleware/admin_test.go`
```go
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func runWithRole(role string, hasAdminID bool) int {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x", func(c *gin.Context) {
		if role != "" {
			c.Set("auth_role", role)
		}
		if hasAdminID {
			c.Set("admin_id", uint(1))
		}
		c.Next()
	}, RequireAdmin(), func(c *gin.Context) { c.Status(http.StatusOK) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/x", nil)
	r.ServeHTTP(w, req)
	return w.Code
}

func TestRequireAdmin(t *testing.T) {
	if code := runWithRole("admin", true); code != http.StatusOK {
		t.Fatalf("管理员应放行，实际 %d", code)
	}
	if code := runWithRole("user", false); code != http.StatusForbidden {
		t.Fatalf("普通用户应 403，实际 %d", code)
	}
	if code := runWithRole("admin", false); code != http.StatusForbidden {
		t.Fatalf("缺 admin_id 应 403，实际 %d", code)
	}
}
```

**Step 2: 运行确认失败**
Run: `go test ./middleware/ -run TestRequireAdmin -v`
Expected: FAIL（`undefined: RequireAdmin`）。

**Step 3: 实现中间件** `backend/middleware/admin.go`
```go
// Package middleware 管理后台鉴权中间件
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireAdmin 仅放行携带有效管理员身份（role=admin 且存在 admin_id）的请求
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("auth_role") != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "需要管理员权限"})
			c.Abort()
			return
		}
		if _, ok := c.Get("admin_id"); !ok {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "需要管理员权限"})
			c.Abort()
			return
		}
		c.Next()
	}
}
```

**Step 4: 让 `Auth` 提取 `admin_id`** `backend/middleware/cors.go`
在 `Auth` 中间件（约 L50-57）已解析 `claims` 的代码块内追加：
```go
			if aid, ok := claims["admin_id"].(float64); ok {
				c.Set("admin_id", uint(aid))
			}
```

**Step 5: 运行测试确认通过**
Run: `go test ./middleware/ -run TestRequireAdmin -v`
Expected: PASS。

**Step 6: Commit**
```bash
git add backend/middleware/admin.go backend/middleware/admin_test.go backend/middleware/cors.go
git commit -m "feat(admin): 新增 RequireAdmin 鉴权中间件"
```

---

## Task 4：用户管理接口

**Files:**
- Create: `backend/controller/admin_user.go`

**Step 1: 实现** `backend/controller/admin_user.go`
```go
// Package controller 管理后台：用户管理接口
package controller

import (
	"net/http"
	"strconv"
	"strings"

	"mini-app-backend/database"
	"mini-app-backend/model"

	"github.com/gin-gonic/gin"
)

func queryInt(c *gin.Context, key string, def, max int) int {
	n, err := strconv.Atoi(c.Query(key))
	if err != nil || n <= 0 {
		n = def
	}
	if max > 0 && n > max {
		n = max
	}
	return n
}

// ListAdminUsers 用户分页列表，支持按昵称 / 手机号模糊搜索
func ListAdminUsers(c *gin.Context) {
	page := queryInt(c, "page", 1, 0)
	size := queryInt(c, "size", 20, 100)
	keyword := strings.TrimSpace(c.Query("keyword"))

	q := database.DB.Model(&model.User{})
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("nickname LIKE ? OR phone LIKE ?", like, like)
	}

	var total int64
	q.Count(&total)

	var users []model.User
	q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&users)

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"list": users, "total": total, "page": page, "size": size,
	}})
}

// GetAdminUser 用户详情，附带测评 / 合盘记录数
func GetAdminUser(c *gin.Context) {
	id := c.Param("id")
	var user model.User
	if err := database.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "用户不存在"})
		return
	}

	var assessmentCount, relationCount int64
	database.DB.Model(&model.Assessment{}).Where("user_id = ?", user.ID).Count(&assessmentCount)
	database.DB.Model(&model.Relation{}).Where("user_id = ?", user.ID).Count(&relationCount)

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"user":             user,
		"assessment_count": assessmentCount,
		"relation_count":   relationCount,
	}})
}
```

**Step 2: 编译**
Run: `go build ./...`
Expected: exit 0。

**Step 3: Commit**
```bash
git add backend/controller/admin_user.go
git commit -m "feat(admin): 用户管理列表与详情接口"
```

---

## Task 5：AI 用量明细接口

**Files:**
- Create: `backend/controller/admin_usage.go`

**Step 1: 实现** `backend/controller/admin_usage.go`
```go
// Package controller 管理后台：AI 用量明细接口
package controller

import (
	"net/http"
	"strconv"
	"strings"

	"mini-app-backend/database"
	"mini-app-backend/model"

	"github.com/gin-gonic/gin"
)

// usageAgg 按 user_key 聚合的用量行
type usageAgg struct {
	UserKey          string  `json:"user_key"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CompletionTokens int64   `json:"completion_tokens"`
	TotalTokens      int64   `json:"total_tokens"`
	CostYuan         float64 `json:"cost_yuan"`
	Requests         int64   `json:"requests"`
}

// displayName 把身份键转成可读名称：u:1 → 用户昵称/手机号，ip:x → 游客
func displayName(key string, names map[string]string) (string, bool) {
	if strings.HasPrefix(key, "u:") {
		if n, ok := names[key]; ok && n != "" {
			return n, true
		}
		return "用户 " + strings.TrimPrefix(key, "u:"), true
	}
	return "游客 " + strings.TrimPrefix(key, "ip:"), false
}

// fillNames 批量把 u:<id> 解析为昵称 / 手机号
func fillNames(keys []string) map[string]string {
	ids := make([]uint, 0, len(keys))
	for _, k := range keys {
		if !strings.HasPrefix(k, "u:") {
			continue
		}
		if id, err := strconv.Atoi(strings.TrimPrefix(k, "u:")); err == nil {
			ids = append(ids, uint(id))
		}
	}
	names := map[string]string{}
	if len(ids) == 0 {
		return names
	}
	var users []model.User
	database.DB.Where("id IN ?", ids).Find(&users)
	for _, u := range users {
		name := u.Nickname
		if name == "" && u.Phone != nil {
			name = *u.Phone
		}
		names["u:"+strconv.Itoa(int(u.ID))] = name
	}
	return names
}

// dateRange 依据可选的 from/to（格式 2006-01-02）拼出 where 条件
func applyDateRange(q *gorm.DB, c *gin.Context) *gorm.DB {
	if from := c.Query("from"); from != "" {
		q = q.Where("date >= ?", from)
	}
	if to := c.Query("to"); to != "" {
		q = q.Where("date <= ?", to)
	}
	return q
}

// AdminUsageSummary 按用户汇总 AI 用量，花费倒排
func AdminUsageSummary(c *gin.Context) {
	q := applyDateRange(database.DB.Model(&model.TokenUsage{}), c)

	var rows []usageAgg
	q.Select("user_key, SUM(prompt_tokens) AS prompt_tokens, SUM(completion_tokens) AS completion_tokens, "+
		"SUM(total_tokens) AS total_tokens, SUM(cost_yuan) AS cost_yuan, SUM(requests) AS requests").
		Group("user_key").Order("cost_yuan DESC").Limit(200).Scan(&rows)

	keys := make([]string, 0, len(rows))
	for _, r := range rows {
		keys = append(keys, r.UserKey)
	}
	names := fillNames(keys)

	type item struct {
		usageAgg
		Name    string `json:"name"`
		IsUser  bool   `json:"is_user"`
	}
	list := make([]item, 0, len(rows))
	var totalTokens int64
	var totalCost float64
	var totalReq int64
	for _, r := range rows {
		name, isUser := displayName(r.UserKey, names)
		list = append(list, item{usageAgg: r, Name: name, IsUser: isUser})
		totalTokens += r.TotalTokens
		totalCost += r.CostYuan
		totalReq += r.Requests
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"list": list,
		"totals": gin.H{"total_tokens": totalTokens, "cost_yuan": totalCost, "requests": totalReq},
	}})
}

// AdminUsageRecords 用量明细行（user_key × date），支持分页与筛选
func AdminUsageRecords(c *gin.Context) {
	page := queryInt(c, "page", 1, 0)
	size := queryInt(c, "size", 20, 100)

	q := applyDateRange(database.DB.Model(&model.TokenUsage{}), c)
	if uk := strings.TrimSpace(c.Query("user_key")); uk != "" {
		q = q.Where("user_key = ?", uk)
	}

	var total int64
	q.Count(&total)

	var rows []model.TokenUsage
	q.Order("date DESC, id DESC").Offset((page - 1) * size).Limit(size).Find(&rows)

	keys := make([]string, 0, len(rows))
	for _, r := range rows {
		keys = append(keys, r.UserKey)
	}
	names := fillNames(keys)

	type item struct {
		model.TokenUsage
		Name   string `json:"name"`
		IsUser bool   `json:"is_user"`
	}
	list := make([]item, 0, len(rows))
	for _, r := range rows {
		name, isUser := displayName(r.UserKey, names)
		list = append(list, item{TokenUsage: r, Name: name, IsUser: isUser})
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"list": list, "total": total, "page": page, "size": size,
	}})
}

// AdminUsageTrend 近 N 天每日 token 与花费趋势
func AdminUsageTrend(c *gin.Context) {
	days := queryInt(c, "days", 7, 90)

	type trendRow struct {
		Date        string  `json:"date"`
		TotalTokens int64   `json:"total_tokens"`
		CostYuan    float64 `json:"cost_yuan"`
		Requests    int64   `json:"requests"`
	}
	var rows []trendRow
	database.DB.Model(&model.TokenUsage{}).
		Select("date, SUM(total_tokens) AS total_tokens, SUM(cost_yuan) AS cost_yuan, SUM(requests) AS requests").
		Group("date").Order("date DESC").Limit(days).Scan(&rows)

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": rows})
}
```
> 注：`applyDateRange` 使用了 `*gorm.DB`，文件顶部 import 需包含 `"gorm.io/gorm"`。

**Step 2: 编译**
Run: `go build ./...`
Expected: exit 0。

**Step 3: Commit**
```bash
git add backend/controller/admin_usage.go
git commit -m "feat(admin): AI 用量汇总、明细与趋势接口"
```

---

## Task 6：路由接入

**Files:**
- Modify: `backend/router/router.go`

**Step 1: 在 `v1` 分组内注册管理后台路由**（与已有 `admin` 运维分组并存，路径不冲突）
```go
		// 管理后台登录（公开 + 限流）
		v1.POST("/admin/login", middleware.RateLimit(5), controller.AdminLogin)

		// 管理后台（仅管理员身份）
		adminMgmt := v1.Group("/admin")
		adminMgmt.Use(middleware.Auth(cfg.JWT.Secret), middleware.RequireAdmin())
		{
			adminMgmt.GET("/me", controller.AdminMe)
			adminMgmt.GET("/users", controller.ListAdminUsers)
			adminMgmt.GET("/users/:id", controller.GetAdminUser)
			adminMgmt.GET("/usage/summary", controller.AdminUsageSummary)
			adminMgmt.GET("/usage/records", controller.AdminUsageRecords)
			adminMgmt.GET("/usage/trend", controller.AdminUsageTrend)
		}
```

**Step 2: 编译并跑全量测试**
Run: `gofmt -l .; go build ./...; go test ./...`
Expected: `gofmt` 无输出；build / test 均 exit 0。

**Step 3: 冒烟测试（本地起服务后）**
Run:
```bash
curl -s -X POST http://127.0.0.1:8080/api/v1/admin/login -H "Content-Type: application/json" -d "{\"username\":\"admin\",\"password\":\"ChangeMe_123456\"}"
```
Expected: 返回 `{"code":0,...,"data":{"token":"..."}}`。用该 token 请求 `/api/v1/admin/users` 应返回用户列表；不带 token 应返回 403。

**Step 4: Commit**
```bash
git add backend/router/router.go
git commit -m "feat(admin): 接入管理后台路由与鉴权"
```

---

## Task 7：前端请求封装

**Files:**
- Create: `frontend/src/utils/adminRequest.js`

**Step 1: 实现**
```js
/**
 * 管理后台请求封装：使用独立的管理员 token（与 C 端 token 物理隔离）。
 */
import { BASE_URL } from '@/utils/request.js'

const ADMIN_TOKEN_KEY = 'admin_token'

export function getAdminToken() {
  return uni.getStorageSync(ADMIN_TOKEN_KEY) || ''
}

export function setAdminToken(token) {
  uni.setStorageSync(ADMIN_TOKEN_KEY, token)
}

export function clearAdminToken() {
  uni.removeStorageSync(ADMIN_TOKEN_KEY)
}

// 未登录 / 越权时清 token 并跳回管理员登录页
function toLogin() {
  clearAdminToken()
  uni.redirectTo({ url: '/pages/admin-login/admin-login' })
}

export function adminRequest(url, method = 'GET', data = null) {
  return new Promise((resolve, reject) => {
    uni.request({
      url: `${BASE_URL}${url}`,
      method,
      data,
      header: { Authorization: `Bearer ${getAdminToken()}` },
      success: (res) => {
        if (res.statusCode === 401 || res.statusCode === 403) {
          toLogin()
          reject(new Error(res.data?.msg || '鉴权失败'))
          return
        }
        resolve(res.data)
      },
      fail: (err) => reject(err),
    })
  })
}
```

**Step 2: Commit**
```bash
git add frontend/src/utils/adminRequest.js
git commit -m "feat(admin): 前端管理员请求封装"
```

---

## Task 8：管理员登录页

**Files:**
- Create: `frontend/src/pages/admin-login/admin-login.vue`
- Modify: `frontend/src/pages.json`

**Step 1: 页面** `frontend/src/pages/admin-login/admin-login.vue`
```vue
<!-- admin-login.vue - 管理后台登录 -->
<template>
  <view class="login">
    <view class="card">
      <text class="title">管理后台</text>
      <input class="input" v-model="username" placeholder="管理员账号" />
      <input class="input" v-model="password" type="password" placeholder="密码" />
      <button class="btn" :disabled="loading" @tap="submit">登 录</button>
      <text class="err" v-if="msg">{{ msg }}</text>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { request } from '@/utils/request.js'
import { setAdminToken } from '@/utils/adminRequest.js'

const username = ref('')
const password = ref('')
const loading = ref(false)
const msg = ref('')

async function submit() {
  if (!username.value || !password.value) {
    msg.value = '请输入账号和密码'
    return
  }
  loading.value = true
  msg.value = ''
  try {
    const res = await request('/api/v1/admin/login', 'POST', {
      username: username.value,
      password: password.value,
    })
    if (res.code === 0 && res.data?.token) {
      setAdminToken(res.data.token)
      uni.redirectTo({ url: '/pages/admin-console/users' })
    } else {
      msg.value = res.msg || '登录失败'
    }
  } catch (e) {
    msg.value = '网络异常，请稍后再试'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login { min-height: 100vh; display: flex; align-items: center; justify-content: center; background: #f5f5f5; padding: 40rpx; }
.card { width: 100%; max-width: 640rpx; background: #fff; border-radius: 20rpx; padding: 48rpx 40rpx; box-shadow: 0 8rpx 32rpx rgba(0,0,0,.06); }
.title { display: block; font-size: 40rpx; font-weight: 600; text-align: center; margin-bottom: 40rpx; color: #0f172a; }
.input { height: 88rpx; background: #f1f5f9; border-radius: 12rpx; padding: 0 24rpx; margin-bottom: 24rpx; font-size: 28rpx; }
.btn { background: #0ea5a4; color: #fff; border-radius: 12rpx; font-size: 30rpx; margin-top: 8rpx; }
.err { display: block; color: #ef4444; font-size: 24rpx; text-align: center; margin-top: 20rpx; }
</style>
```

**Step 2: 注册页面** `frontend/src/pages.json`
在 `pages` 数组末尾追加（tabBar 之前）：
```json
    {
      "path": "pages/admin-login/admin-login",
      "style": { "navigationBarTitleText": "管理员登录" }
    },
    {
      "path": "pages/admin-console/users",
      "style": { "navigationBarTitleText": "用户管理" }
    },
    {
      "path": "pages/admin-console/usage",
      "style": { "navigationBarTitleText": "AI 用量" }
    }
```

**Step 3: Commit**
```bash
git add frontend/src/pages/admin-login/admin-login.vue frontend/src/pages.json
git commit -m "feat(admin): 管理员登录页与路由注册"
```

---

## Task 9：用户管理页

**Files:**
- Create: `frontend/src/pages/admin-console/users.vue`

**Step 1: 实现**（列表 + 搜索 + 分页 + 详情弹层）
```vue
<!-- users.vue - 管理后台：用户管理 -->
<template>
  <view class="page">
    <view class="toolbar">
      <input class="search" v-model="keyword" placeholder="搜索昵称 / 手机号" @confirm="reload" />
      <button class="mini-btn" @tap="reload">搜索</button>
      <button class="mini-btn ghost" @tap="goUsage">AI 用量</button>
    </view>

    <view class="row head">
      <text class="c-id">ID</text>
      <text class="c-name">昵称</text>
      <text class="c-phone">手机号</text>
      <text class="c-op">操作</text>
    </view>

    <view class="row" v-for="u in list" :key="u.id">
      <text class="c-id">{{ u.id }}</text>
      <text class="c-name">{{ u.nickname || '游客' }}</text>
      <text class="c-phone">{{ u.phone || '-' }}</text>
      <text class="c-op link" @tap="openDetail(u.id)">详情</text>
    </view>

    <view class="pager">
      <button class="mini-btn ghost" :disabled="page <= 1" @tap="prev">上一页</button>
      <text class="pager-text">{{ page }} / {{ maxPage }}（共 {{ total }} 条）</text>
      <button class="mini-btn ghost" :disabled="page >= maxPage" @tap="next">下一页</button>
    </view>

    <view class="mask" v-if="detail" @tap="detail = null">
      <view class="dialog" @tap.stop>
        <text class="d-title">用户详情 #{{ detail.user.id }}</text>
        <text class="d-line">昵称：{{ detail.user.nickname || '游客' }}</text>
        <text class="d-line">手机号：{{ detail.user.phone || '-' }}</text>
        <text class="d-line">测评记录：{{ detail.assessment_count }} 次</text>
        <text class="d-line">合盘记录：{{ detail.relation_count }} 次</text>
        <button class="mini-btn" @tap="detail = null">关闭</button>
      </view>
    </view>

    <text class="msg" v-if="msg">{{ msg }}</text>
  </view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { adminRequest } from '@/utils/adminRequest.js'

const list = ref([])
const total = ref(0)
const page = ref(1)
const size = 20
const keyword = ref('')
const detail = ref(null)
const msg = ref('')

const maxPage = computed(() => Math.max(1, Math.ceil(total.value / size)))

async function load() {
  msg.value = ''
  const res = await adminRequest(
    `/api/v1/admin/users?page=${page.value}&size=${size}&keyword=${encodeURIComponent(keyword.value)}`
  )
  if (res.code === 0) {
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } else {
    msg.value = res.msg || '加载失败'
  }
}

function reload() {
  page.value = 1
  load()
}
function prev() {
  if (page.value > 1) { page.value--; load() }
}
function next() {
  if (page.value < maxPage.value) { page.value++; load() }
}
async function openDetail(id) {
  const res = await adminRequest(`/api/v1/admin/users/${id}`)
  if (res.code === 0) detail.value = res.data
}
function goUsage() {
  uni.redirectTo({ url: '/pages/admin-console/usage' })
}

load()
</script>

<style scoped>
.page { padding: 24rpx; background: #f5f5f5; min-height: 100vh; }
.toolbar { display: flex; gap: 16rpx; margin-bottom: 20rpx; }
.search { flex: 1; height: 76rpx; background: #fff; border-radius: 12rpx; padding: 0 20rpx; font-size: 26rpx; }
.mini-btn { height: 76rpx; line-height: 76rpx; font-size: 26rpx; padding: 0 24rpx; background: #0ea5a4; color: #fff; border-radius: 12rpx; margin: 0; }
.mini-btn.ghost { background: #fff; color: #0ea5a4; border: 2rpx solid #0ea5a4; }
.row { display: flex; align-items: center; background: #fff; padding: 24rpx 20rpx; border-radius: 12rpx; margin-bottom: 12rpx; font-size: 26rpx; }
.head { background: #e2e8f0; font-weight: 600; }
.c-id { width: 80rpx; }
.c-name { flex: 1; }
.c-phone { flex: 1; color: #64748b; }
.c-op { width: 100rpx; text-align: center; }
.link { color: #0ea5a4; }
.pager { display: flex; align-items: center; justify-content: space-between; margin-top: 20rpx; }
.pager-text { font-size: 24rpx; color: #64748b; }
.mask { position: fixed; inset: 0; background: rgba(0,0,0,.4); display: flex; align-items: center; justify-content: center; }
.dialog { width: 78%; background: #fff; border-radius: 20rpx; padding: 40rpx; }
.d-title { display: block; font-size: 32rpx; font-weight: 600; margin-bottom: 24rpx; }
.d-line { display: block; font-size: 28rpx; color: #334155; margin-bottom: 12rpx; }
.msg { display: block; text-align: center; color: #ef4444; margin-top: 20rpx; font-size: 24rpx; }
</style>
```

**Step 2: Commit**
```bash
git add frontend/src/pages/admin-console/users.vue
git commit -m "feat(admin): 后台用户管理页"
```

---

## Task 10：AI 用量页

**Files:**
- Create: `frontend/src/pages/admin-console/usage.vue`

**Step 1: 实现**（汇总卡片 + 按用户列表 + 趋势）
```vue
<!-- usage.vue - 管理后台：AI 用量明细 -->
<template>
  <view class="page">
    <view class="totals">
      <view class="totals-item">
        <text class="t-label">总调用次数</text>
        <text class="t-value">{{ totals.requests }}</text>
      </view>
      <view class="totals-item">
        <text class="t-label">总 Token</text>
        <text class="t-value">{{ totals.total_tokens }}</text>
      </view>
      <view class="totals-item">
        <text class="t-label">预估花费</text>
        <text class="t-value">¥{{ Number(totals.cost_yuan).toFixed(4) }}</text>
      </view>
    </view>

    <view class="toolbar">
      <button class="mini-btn ghost" @tap="goUsers">← 用户管理</button>
      <button class="mini-btn" @tap="load">刷新</button>
    </view>

    <view class="row head">
      <text class="c-name">使用者</text>
      <text class="c-num">次数</text>
      <text class="c-num">Token</text>
      <text class="c-num">花费(¥)</text>
    </view>
    <view class="row" v-for="(it, i) in list" :key="i">
      <text class="c-name">{{ it.name }}</text>
      <text class="c-num">{{ it.requests }}</text>
      <text class="c-num">{{ it.total_tokens }}</text>
      <text class="c-num">{{ Number(it.cost_yuan).toFixed(4) }}</text>
    </view>

    <text class="empty" v-if="!list.length">暂无用量数据</text>
    <text class="msg" v-if="msg">{{ msg }}</text>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { adminRequest } from '@/utils/adminRequest.js'

const list = ref([])
const totals = ref({ requests: 0, total_tokens: 0, cost_yuan: 0 })
const msg = ref('')

async function load() {
  msg.value = ''
  const res = await adminRequest('/api/v1/admin/usage/summary')
  if (res.code === 0) {
    list.value = res.data.list || []
    totals.value = res.data.totals || totals.value
  } else {
    msg.value = res.msg || '加载失败'
  }
}
function goUsers() {
  uni.redirectTo({ url: '/pages/admin-console/users' })
}

load()
</script>

<style scoped>
.page { padding: 24rpx; background: #f5f5f5; min-height: 100vh; }
.totals { display: flex; gap: 16rpx; margin-bottom: 20rpx; }
.totals-item { flex: 1; background: #fff; border-radius: 16rpx; padding: 24rpx; display: flex; flex-direction: column; gap: 8rpx; }
.t-label { font-size: 22rpx; color: #64748b; }
.t-value { font-size: 30rpx; font-weight: 600; color: #0f172a; }
.toolbar { display: flex; justify-content: space-between; margin-bottom: 20rpx; }
.mini-btn { height: 68rpx; line-height: 68rpx; font-size: 26rpx; padding: 0 24rpx; background: #0ea5a4; color: #fff; border-radius: 12rpx; margin: 0; }
.mini-btn.ghost { background: #fff; color: #0ea5a4; border: 2rpx solid #0ea5a4; }
.row { display: flex; align-items: center; background: #fff; padding: 24rpx 20rpx; border-radius: 12rpx; margin-bottom: 12rpx; font-size: 26rpx; }
.head { background: #e2e8f0; font-weight: 600; }
.c-name { flex: 1.4; }
.c-num { flex: 1; text-align: right; color: #475569; }
.empty, .msg { display: block; text-align: center; color: #94a3b8; margin-top: 40rpx; font-size: 26rpx; }
.msg { color: #ef4444; }
</style>
```

**Step 2: 构建验证**
Run: `npm run build:h5`（在 `frontend/` 下）
Expected: `Build complete`，exit 0。

**Step 3: Commit**
```bash
git add frontend/src/pages/admin-console/usage.vue
git commit -m "feat(admin): 后台 AI 用量明细页"
```

---

## Task 11：端到端验收

**Step 1: 后端构建 + 测试**
Run: `cd backend; gofmt -l .; go build ./...; go test ./...`
Expected: 无输出 / exit 0。

**Step 2: 前端构建**
Run: `cd frontend; npm run build:h5`
Expected: `Build complete`。

**Step 3: 本地联调**
- 启动后端（`.env.development` 已含 ADMIN_USERNAME/ADMIN_PASSWORD）。
- H5 打开 `/pages/admin-login/admin-login`，用种子账号登录 → 跳用户管理。
- 用户管理：搜索、翻页、打开详情正常。
- AI 用量：汇总卡片与用户列表有数据（若无数据，先在小程序端发起一次 AI 对话再刷新）。
- 未登录直接访问 `/pages/admin-console/users` 应自动跳回登录页。

**Step 4: 合并/推送**
```bash
git checkout main
git merge --no-ff feat/admin-console
git push origin main
```

---

## 五、验收清单
- [ ] 未携带管理员 token 访问 `/api/v1/admin/users` 返回 403
- [ ] C 端用户 token（role=user）访问管理接口返回 403
- [ ] 管理员 JWT 不含 `user_id`，不能用于 C 端接口
- [ ] 错误密码登录返回 401 且文案不区分账号是否存在
- [ ] 管理员密码以 bcrypt 哈希存储，`admins` 表无明文
- [ ] 用户列表分页/搜索正确，`size` 上限 100
- [ ] AI 用量按用户汇总、花费倒排，`u:*` 显示昵称/手机号、`ip:*` 显示游客
- [ ] `go test ./...` 与 `npm run build:h5` 均通过
- [ ] 无新增前端依赖

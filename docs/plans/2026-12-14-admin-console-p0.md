# PC 端管理后台 P0 实施计划（地基与权限）

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development（本会话逐任务执行）.

**Goal:** 在现有 uni-app 工程内新增一套**仅 PC 可访问、需管理员权限**的桌面式管理后台地基：PC 布局框架、登录会话、基础 RBAC（角色 + 菜单/按钮权限）、管理员账号管理、数据量化概览、用户管理、AI 用量明细。

**Architecture:** 后端继续用 Gin + GORM + MySQL + JWT。新增 `roles` 表（权限 JSON 数组）与 `admins.role_key`；管理员 JWT 在原有 `role=admin`（身份标记）之外，新增 `admin_role`（RBAC 角色 key）claim；新增 `RequirePermission(key)` 中间件做二次校验。前端在 uni-app 工程内新增一个 PC 布局 shell 页面（左侧导航 + 顶栏 + 内容区，内容按菜单切换为组件），配合「仅 PC + 管理员 token」守卫，与 C 端完全隔离。

**Tech Stack:** Go 1.25 / Gin / GORM / MySQL / golang-jwt v5 / bcrypt；uni-app(Vue3) / Vite / H5（PC）。

---

## 一、范围（P0）

**做：**
- PC 布局框架（左导航 + 顶栏 + 内容区），**仅 PC** 可进入（H5 宽度 < 992 或非 H5 → 拦截）
- 与 C 端隔离：管理页面不进入任何 C 端导航；小程序端运行时拦截
- 管理员登录/登出/会话（复用现有 admin JWT，新增 `admin_role`）
- 基础 RBAC：`roles` 表 + 固定权限目录 + `RequirePermission` 中间件 + 前端按权限渲染菜单/按钮
- 管理员账号管理（增删改查、重置密码、启停，超管专有）
- 角色权限管理（增删改、权限勾选，超管专有）
- 概览 Dashboard（数据量化统计）
- 用户管理（迁 PC）
- AI 用量明细（迁 PC）

**不做（P1/P2）：** AI 提示词/性格/题库/话题/人设配置化、额度策略、测评/合盘记录管理、接口管理 PC 版、系统运维 PC 版、审计表、i18n。

## 二、权限目录（P0 固定）

| key | 名称 | 域 |
|---|---|---|
| `dashboard` | 概览 | 数据 |
| `user:read` | 用户查看 | 用户 |
| `user:write` | 用户编辑 | 用户 |
| `usage:read` | AI 用量查看 | AI |
| `admin:manage` | 管理员账号管理 | 权限 |
| `role:manage` | 角色权限管理 | 权限 |

- 内置角色：`super`（超级管理员，**恒有全部权限**）、`ops`（运营：dashboard/user:read/user:write/usage:read）、`viewer`（只读：dashboard/user:read/usage:read）。
- 自定义角色权限由 `roles.permissions`（JSON 字符串数组）存储。

## 三、接口契约（统一响应 `{code,msg,data}`）

| 方法 | 路径 | 权限 | 说明 |
|---|---|---|---|
| POST | `/api/v1/admin/login` | 公开+限流 | 登录，返回 `data.token`、`data.admin`(含 `role_key`) |
| GET | `/api/v1/admin/me` | Admin | 当前管理员 + `permissions` |
| GET | `/api/v1/admin/dashboard` | `dashboard` | 量化统计 |
| GET | `/api/v1/admin/users` | `user:read` | 用户分页列表 |
| GET | `/api/v1/admin/users/:id` | `user:read` | 用户详情 |
| GET | `/api/v1/admin/usage/summary` | `usage:read` | 用量按用户汇总 |
| GET | `/api/v1/admin/usage/records` | `usage:read` | 用量明细 |
| GET | `/api/v1/admin/usage/trend` | `usage:read` | 用量趋势 |
| GET | `/api/v1/admin/permissions` | `role:manage` | 权限目录 |
| GET | `/api/v1/admin/roles` | `role:manage` | 角色列表 |
| POST | `/api/v1/admin/roles` | `role:manage` | 新建角色 |
| PUT | `/api/v1/admin/roles/:id` | `role:manage` | 更新角色 |
| DELETE | `/api/v1/admin/roles/:id` | `role:manage` | 删除角色（内置禁止） |
| GET | `/api/v1/admin/admins` | `admin:manage` | 管理员列表 |
| POST | `/api/v1/admin/admins` | `admin:manage` | 新建管理员 |
| PUT | `/api/v1/admin/admins/:id` | `admin:manage` | 更新管理员 |
| PUT | `/api/v1/admin/admins/:id/password` | `admin:manage` | 重置密码 |
| DELETE | `/api/v1/admin/admins/:id` | `admin:manage` | 删除管理员 |

## 四、安全设计

- 身份与权限分离：JWT `role=admin` 表身份（`RequireAdmin` 用），`admin_role` 表 RBAC 角色（`RequirePermission` 用），互不干扰。
- `super` 角色短路放行；其余角色按 `roles.permissions` 判定；角色不存在 → 403。
- 账号安全：`admin:manage` 禁止删除/停用自己；禁止删除最后一个 `super`；密码仍 bcrypt(cost 12)。
- 前端守卫：非 PC 一律拦截；无 `admin_token` 跳登录；菜单/按钮按 `permissions` 渲染；越权由后端二次拒绝。
- C 端隔离：管理页面不注册进 C 端入口；小程序端（`#ifndef H5`）加载即拦截并提示。

---

## Task 1：角色模型 + 迁移 + 角色种子

**Files:**
- Create: `backend/model/role.go`
- Modify: `backend/model/admin.go`
- Modify: `backend/database/mysql.go`

**Step 1: 新建角色模型** `backend/model/role.go`
```go
// Package model 后台角色模型定义
package model

import "time"

// Role 后台角色：一组权限的集合，权限以 JSON 字符串数组存储
type Role struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	Key         string    `gorm:"size:64;uniqueIndex;not null" json:"key"` // 角色标识，如 super/ops/viewer
	Name        string    `gorm:"size:64;not null" json:"name"`            // 展示名
	Permissions string    `gorm:"type:text" json:"permissions"`            // JSON 数组，如 ["dashboard","user:read"]
	Builtin     bool      `gorm:"default:false" json:"builtin"`            // 内置角色不可删除
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
```

**Step 2: Admin 增加 RoleKey** `backend/model/admin.go`
在 `Status` 字段下方新增：
```go
	RoleKey      string     `gorm:"size:64;default:viewer" json:"role_key"` // 关联 roles.key
```

**Step 3: 迁移与种子** `backend/database/mysql.go`
- `AutoMigrate(...)` 参数追加 `&model.Role{}`。
- 在 `seedAdmin()` 之后调用 `seedRole()`（顺序：先角色后管理员更稳，可写成 `seedRole(); seedAdmin()`）。
- 修改 `seedAdmin()` 创建管理员时带上 `RoleKey: "super"`。
- 新增：
```go
// seedRole 创建内置角色，并确保至少存在一个 super 管理员
func seedRole() {
	builtin := []model.Role{
		{Key: "super", Name: "超级管理员", Permissions: "[]", Builtin: true},
		{Key: "ops", Name: "运营", Permissions: `["dashboard","user:read","user:write","usage:read"]`, Builtin: true},
		{Key: "viewer", Name: "只读", Permissions: `["dashboard","user:read","usage:read"]`, Builtin: true},
	}
	for i := range builtin {
		var cnt int64
		DB.Model(&model.Role{}).Where("key = ?", builtin[i].Key).Count(&cnt)
		if cnt == 0 {
			DB.Create(&builtin[i])
		}
	}

	// 确保至少有一个 super 管理员：若一个都没有，把最早的管理员提升为 super
	var superCnt int64
	DB.Model(&model.Admin{}).Where("role_key = ?", "super").Count(&superCnt)
	if superCnt == 0 {
		var first model.Admin
		if err := DB.Order("id ASC").First(&first).Error; err == nil {
			DB.Model(&first).Update("role_key", "super")
			log.Printf("已将管理员 %s 提升为超级管理员", first.Username)
		}
	}
}
```

**Step 4: 编译**
Run: `go build ./...`
Expected: exit 0。

---

## Task 2：权限工具 + `RequirePermission` 中间件（含测试）

**Files:**
- Create: `backend/service/permission.go`
- Create: `backend/middleware/rbac.go`
- Modify: `backend/middleware/cors.go`
- Test: `backend/middleware/rbac_test.go`

**Step 1: 权限目录与工具** `backend/service/permission.go`
```go
// Package service 权限目录与判定工具
package service

import "encoding/json"

// PermItem 权限项（供前端渲染勾选）
type PermItem struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Group string `json:"group"`
}

// PermissionCatalog 全部权限点（P0）
var PermissionCatalog = []PermItem{
	{Key: "dashboard", Name: "概览", Group: "数据"},
	{Key: "user:read", Name: "用户查看", Group: "用户"},
	{Key: "user:write", Name: "用户编辑", Group: "用户"},
	{Key: "usage:read", Name: "AI 用量查看", Group: "AI"},
	{Key: "admin:manage", Name: "管理员账号管理", Group: "权限"},
	{Key: "role:manage", Name: "角色权限管理", Group: "权限"},
}

// PermissionExists 校验权限 key 是否合法
func PermissionExists(key string) bool {
	for _, p := range PermissionCatalog {
		if p.Key == key {
			return true
		}
	}
	return false
}

// ParsePermissions 解析 JSON 权限数组，异常时返回空切片
func ParsePermissions(s string) []string {
	var out []string
	if s == "" {
		return out
	}
	_ = json.Unmarshal([]byte(s), &out)
	return out
}

// HasPermission 判断权限集合是否包含某权限
func HasPermission(perms []string, key string) bool {
	for _, p := range perms {
		if p == key {
			return true
		}
	}
	return false
}

// AllPermissionKeys 返回全部权限 key（供 super 角色使用）
func AllPermissionKeys() []string {
	out := make([]string, 0, len(PermissionCatalog))
	for _, p := range PermissionCatalog {
		out = append(out, p.Key)
	}
	return out
}
```

**Step 2: 先写失败的测试** `backend/middleware/rbac_test.go`
```go
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func runPerm(adminRole string, key string) int {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x", func(c *gin.Context) {
		if adminRole != "" {
			c.Set("admin_role", adminRole)
		}
		c.Next()
	}, RequirePermission(key), func(c *gin.Context) { c.Status(http.StatusOK) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/x", nil)
	r.ServeHTTP(w, req)
	return w.Code
}

func TestRequirePermission(t *testing.T) {
	// super 短路放行
	if code := runPerm("super", "role:manage"); code != http.StatusOK {
		t.Fatalf("super 应放行，实际 %d", code)
	}
	// 无角色 → 403
	if code := runPerm("", "dashboard"); code != http.StatusForbidden {
		t.Fatalf("无角色应 403，实际 %d", code)
	}
}
```
> 注：涉及 DB 的角色判定用例放到 Task 7 的集成冒烟里覆盖（单元测试不依赖真实 DB）。

**Step 3: 运行确认失败**
Run: `go test ./middleware/ -run TestRequirePermission -v`
Expected: FAIL（`undefined: RequirePermission`）。

**Step 4: 实现中间件** `backend/middleware/rbac.go`
```go
// Package middleware 基于角色的权限校验中间件
package middleware

import (
	"net/http"

	"mini-app-backend/database"
	"mini-app-backend/model"
	"mini-app-backend/service"

	"github.com/gin-gonic/gin"
)

// RequirePermission 校验当前管理员是否拥有指定权限（super 角色恒放行）
func RequirePermission(key string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleKey := c.GetString("admin_role")
		if roleKey == "" {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "需要管理员权限"})
			c.Abort()
			return
		}
		if roleKey == "super" {
			c.Next()
			return
		}
		var role model.Role
		if err := database.DB.Where("key = ?", roleKey).First(&role).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "角色不存在"})
			c.Abort()
			return
		}
		if !service.HasPermission(service.ParsePermissions(role.Permissions), key) {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "无权限访问"})
			c.Abort()
			return
		}
		c.Next()
	}
}
```

**Step 5: `Auth` 提取 `admin_role`** `backend/middleware/cors.go`
在 `Auth` 的 claims 解析块内追加：
```go
			if ar, ok := claims["admin_role"].(string); ok {
				c.Set("admin_role", ar)
			}
```

**Step 6: 运行测试确认通过**
Run: `go test ./middleware/ -run TestRequirePermission -v`
Expected: PASS。

---

## Task 3：管理员 token 增加角色 + 登录/me 返回权限

**Files:**
- Modify: `backend/controller/admin_auth.go`
- Modify: `backend/controller/admin_auth_test.go`

**Step 1: 调整测试** `backend/controller/admin_auth_test.go`
把 `signAdminToken(7)` 改为 `signAdminToken(7, "ops")`，并断言 `claims["admin_role"] == "ops"`。

**Step 2: 实现调整** `backend/controller/admin_auth.go`
- `signAdminToken(adminID uint, roleKey string)`：claims 增加 `"admin_role": roleKey`（保留 `"role": "admin"`）。
- `AdminLogin`：调用 `signAdminToken(admin.ID, admin.RoleKey)`；返回 `admin` 增加 `role_key`。
- 新增内部函数解析权限：
```go
// resolvePermissions 返回管理员的有效权限集合（super 返回全部）
func resolvePermissions(roleKey string) []string {
	if roleKey == "super" {
		return service.AllPermissionKeys()
	}
	var role model.Role
	if err := database.DB.Where("key = ?", roleKey).First(&role).Error; err != nil {
		return []string{}
	}
	return service.ParsePermissions(role.Permissions)
}
```
- `AdminMe`：在返回中增加 `"role_key": admin.RoleKey` 与 `"permissions": resolvePermissions(admin.RoleKey)`。
- import 增加 `"mini-app-backend/service"`。

**Step 3: 运行测试**
Run: `go test ./controller/ -run TestSignAdminToken -v`
Expected: PASS。

---

## Task 4：角色权限管理接口

**Files:**
- Create: `backend/controller/admin_role.go`

**Step 1: 实现**
```go
// Package controller 管理后台：角色与权限管理
package controller

import (
	"encoding/json"
	"net/http"
	"strings"

	"mini-app-backend/database"
	"mini-app-backend/model"
	"mini-app-backend/service"

	"github.com/gin-gonic/gin"
)

// ListPermissions 返回权限目录
func ListPermissions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": service.PermissionCatalog})
}

// ListRoles 角色列表
func ListRoles(c *gin.Context) {
	var roles []model.Role
	database.DB.Order("id ASC").Find(&roles)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": roles})
}

// roleReq 角色写入请求
type roleReq struct {
	Key         string   `json:"key"`
	Name        string   `json:"name" binding:"required"`
	Permissions []string `json:"permissions"`
}

// sanitizePermissions 过滤非法权限 key
func sanitizePermissions(in []string) []string {
	out := make([]string, 0, len(in))
	for _, k := range in {
		if service.PermissionExists(k) {
			out = append(out, k)
		}
	}
	return out
}

// CreateRole 新建角色
func CreateRole(c *gin.Context) {
	var req roleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	req.Key = strings.TrimSpace(req.Key)
	if req.Key == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "角色标识不能为空"})
		return
	}
	var cnt int64
	database.DB.Model(&model.Role{}).Where("key = ?", req.Key).Count(&cnt)
	if cnt > 0 {
		c.JSON(http.StatusConflict, gin.H{"code": 409, "msg": "角色标识已存在"})
		return
	}
	perms, _ := json.Marshal(sanitizePermissions(req.Permissions))
	role := model.Role{Key: req.Key, Name: req.Name, Permissions: string(perms), Builtin: false}
	if err := database.DB.Create(&role).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "创建失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": role})
}

// UpdateRole 更新角色（内置角色仅允许改名称与权限）
func UpdateRole(c *gin.Context) {
	var role model.Role
	if err := database.DB.First(&role, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "角色不存在"})
		return
	}
	var req roleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	role.Name = req.Name
	if role.Key != "super" {
		perms, _ := json.Marshal(sanitizePermissions(req.Permissions))
		role.Permissions = string(perms)
	}
	database.DB.Save(&role)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": role})
}

// DeleteRole 删除角色（内置角色禁止）
func DeleteRole(c *gin.Context) {
	var role model.Role
	if err := database.DB.First(&role, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "角色不存在"})
		return
	}
	if role.Builtin {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "内置角色不可删除"})
		return
	}
	var used int64
	database.DB.Model(&model.Admin{}).Where("role_key = ?", role.Key).Count(&used)
	if used > 0 {
		c.JSON(http.StatusConflict, gin.H{"code": 409, "msg": "仍有管理员使用该角色，无法删除"})
		return
	}
	database.DB.Delete(&role)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}
```

---

## Task 5：管理员账号管理接口

**Files:**
- Create: `backend/controller/admin_account.go`

**Step 1: 实现**
```go
// Package controller 管理后台：管理员账号管理
package controller

import (
	"net/http"
	"strings"

	"mini-app-backend/database"
	"mini-app-backend/model"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// ListAdmins 管理员列表
func ListAdmins(c *gin.Context) {
	var admins []model.Admin
	database.DB.Order("id ASC").Find(&admins)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": admins})
}

// adminCreateReq 新建管理员请求
type adminCreateReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Nickname string `json:"nickname"`
	RoleKey  string `json:"role_key"`
}

// CreateAdmin 新建管理员
func CreateAdmin(c *gin.Context) {
	var req adminCreateReq
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Password) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误（密码至少 8 位）"})
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	var cnt int64
	database.DB.Model(&model.Admin{}).Where("username = ?", req.Username).Count(&cnt)
	if cnt > 0 {
		c.JSON(http.StatusConflict, gin.H{"code": 409, "msg": "账号已存在"})
		return
	}
	if req.RoleKey == "" {
		req.RoleKey = "viewer"
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "密码加密失败"})
		return
	}
	admin := model.Admin{Username: req.Username, PasswordHash: string(hash), Nickname: req.Nickname, RoleKey: req.RoleKey, Status: 1}
	if err := database.DB.Create(&admin).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "创建失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": admin})
}

// adminUpdateReq 更新管理员请求
type adminUpdateReq struct {
	Nickname string `json:"nickname"`
	RoleKey  string `json:"role_key"`
	Status   *int   `json:"status"`
}

// UpdateAdmin 更新管理员（禁止停用/降级自己）
func UpdateAdmin(c *gin.Context) {
	var admin model.Admin
	if err := database.DB.First(&admin, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "管理员不存在"})
		return
	}
	var req adminUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	cur, _ := c.Get("admin_id")
	curID, _ := cur.(uint)
	if admin.ID == curID {
		if req.Status != nil && *req.Status != 1 {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "不能停用当前登录账号"})
			return
		}
		if req.RoleKey != "" && req.RoleKey != "super" {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "不能降级当前登录账号"})
			return
		}
	}
	if req.Nickname != "" {
		admin.Nickname = req.Nickname
	}
	if req.RoleKey != "" {
		admin.RoleKey = req.RoleKey
	}
	if req.Status != nil {
		admin.Status = *req.Status
	}
	database.DB.Save(&admin)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": admin})
}

// adminPwdReq 重置密码请求
type adminPwdReq struct {
	Password string `json:"password" binding:"required"`
}

// ResetAdminPassword 重置管理员密码
func ResetAdminPassword(c *gin.Context) {
	var admin model.Admin
	if err := database.DB.First(&admin, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "管理员不存在"})
		return
	}
	var req adminPwdReq
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Password) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "密码至少 8 位"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "密码加密失败"})
		return
	}
	database.DB.Model(&admin).Update("password_hash", string(hash))
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// DeleteAdmin 删除管理员（禁止删自己、禁止删最后一个 super）
func DeleteAdmin(c *gin.Context) {
	var admin model.Admin
	if err := database.DB.First(&admin, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "管理员不存在"})
		return
	}
	cur, _ := c.Get("admin_id")
	curID, _ := cur.(uint)
	if admin.ID == curID {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "不能删除当前登录账号"})
		return
	}
	if admin.RoleKey == "super" {
		var superCnt int64
		database.DB.Model(&model.Admin{}).Where("role_key = ?", "super").Count(&superCnt)
		if superCnt <= 1 {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "至少保留一个超级管理员"})
			return
		}
	}
	database.DB.Delete(&admin)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}
```

---

## Task 6：概览数据量化统计接口

**Files:**
- Create: `backend/controller/admin_dashboard.go`

**Step 1: 实现**
```go
// Package controller 管理后台：概览量化统计
package controller

import (
	"net/http"
	"time"

	"mini-app-backend/database"
	"mini-app-backend/model"

	"github.com/gin-gonic/gin"
)

// AdminDashboard 汇总后台概览指标
func AdminDashboard(c *gin.Context) {
	var totalUsers, todayUsers int64
	database.DB.Model(&model.User{}).Count(&totalUsers)
	today := time.Now().Format("2006-01-02")
	database.DB.Model(&model.User{}).Where("DATE(created_at) = ?", today).Count(&todayUsers)

	var totalAssessments, totalRelations int64
	database.DB.Model(&model.Assessment{}).Count(&totalAssessments)
	database.DB.Model(&model.Relation{}).Count(&totalRelations)

	type agg struct {
		Tokens   int64   `json:"tokens"`
		Cost     float64 `json:"cost"`
		Requests int64   `json:"requests"`
	}
	var ai agg
	database.DB.Model(&model.TokenUsage{}).
		Select("COALESCE(SUM(total_tokens),0) AS tokens, COALESCE(SUM(cost_yuan),0) AS cost, COALESCE(SUM(requests),0) AS requests").
		Scan(&ai)

	// 近 7 天新增用户
	type dayRow struct {
		Date  string `json:"date"`
		Count int64  `json:"count"`
	}
	var growth []dayRow
	database.DB.Model(&model.User{}).
		Select("DATE(created_at) AS date, COUNT(*) AS count").
		Where("created_at >= ?", time.Now().AddDate(0, 0, -6).Format("2006-01-02")).
		Group("DATE(created_at)").Order("date ASC").Scan(&growth)

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"total_users":       totalUsers,
		"today_users":       todayUsers,
		"total_assessments": totalAssessments,
		"total_relations":   totalRelations,
		"ai": gin.H{
			"total_tokens": ai.Tokens,
			"cost_yuan":    ai.Cost,
			"requests":     ai.Requests,
		},
		"user_growth_7d": growth,
	}})
}
```

---

## Task 7：路由接入 + 编译测试 + 冒烟

**Files:**
- Modify: `backend/router/router.go`

**Step 1: 用权限中间件替换/追加注册**
把现有 `adminMgmt` 分组改为按下述权限分挂（保留 `/admin/login` 公开）：
```go
		// 管理后台（仅管理员身份）
		adminMgmt := v1.Group("/admin")
		adminMgmt.Use(middleware.Auth(cfg.JWT.Secret), middleware.RequireAdmin())
		{
			adminMgmt.GET("/me", controller.AdminMe)
			adminMgmt.GET("/dashboard", middleware.RequirePermission("dashboard"), controller.AdminDashboard)

			adminMgmt.GET("/users", middleware.RequirePermission("user:read"), controller.ListAdminUsers)
			adminMgmt.GET("/users/:id", middleware.RequirePermission("user:read"), controller.GetAdminUser)

			adminMgmt.GET("/usage/summary", middleware.RequirePermission("usage:read"), controller.AdminUsageSummary)
			adminMgmt.GET("/usage/records", middleware.RequirePermission("usage:read"), controller.AdminUsageRecords)
			adminMgmt.GET("/usage/trend", middleware.RequirePermission("usage:read"), controller.AdminUsageTrend)

			adminMgmt.GET("/permissions", middleware.RequirePermission("role:manage"), controller.ListPermissions)
			adminMgmt.GET("/roles", middleware.RequirePermission("role:manage"), controller.ListRoles)
			adminMgmt.POST("/roles", middleware.RequirePermission("role:manage"), controller.CreateRole)
			adminMgmt.PUT("/roles/:id", middleware.RequirePermission("role:manage"), controller.UpdateRole)
			adminMgmt.DELETE("/roles/:id", middleware.RequirePermission("role:manage"), controller.DeleteRole)

			adminMgmt.GET("/admins", middleware.RequirePermission("admin:manage"), controller.ListAdmins)
			adminMgmt.POST("/admins", middleware.RequirePermission("admin:manage"), controller.CreateAdmin)
			adminMgmt.PUT("/admins/:id", middleware.RequirePermission("admin:manage"), controller.UpdateAdmin)
			adminMgmt.PUT("/admins/:id/password", middleware.RequirePermission("admin:manage"), controller.ResetAdminPassword)
			adminMgmt.DELETE("/admins/:id", middleware.RequirePermission("admin:manage"), controller.DeleteAdmin)
		}
```

**Step 2: 编译并跑全量测试**
Run: `gofmt -l .; go build ./...; go test ./...`
Expected: `gofmt` 无输出；build / test 均 exit 0。

**Step 3: 本地冒烟**
启动后端，依次验证：
- 用 `admin / ChangeMe_123456` 登录 → 返回 `role_key=super`。
- `GET /api/v1/admin/me` 带 token → `permissions` 为全部 6 项。
- `GET /api/v1/admin/dashboard` → 返回统计字段。
- 新建一个 `viewer` 角色管理员，用其 token 请求 `GET /api/v1/admin/admins` → 403。

---

## Task 8：前端守卫与请求增强

**Files:**
- Create: `frontend/src/utils/adminGuard.js`
- Modify: `frontend/src/utils/adminRequest.js`

**Step 1: 守卫与菜单** `frontend/src/utils/adminGuard.js`
```js
/**
 * adminGuard.js - 管理后台入口守卫与菜单定义
 * 仅 PC 可进入；与 C 端完全隔离。
 */
import { getAdminInfo } from '@/utils/adminRequest.js'

/** 左侧菜单（key 与权限点对应） */
export const MENU = [
  { key: 'dashboard', label: '概览', perm: 'dashboard' },
  { key: 'users', label: '用户管理', perm: 'user:read' },
  { key: 'usage', label: 'AI 用量', perm: 'usage:read' },
  { key: 'admins', label: '管理员账号', perm: 'admin:manage' },
  { key: 'roles', label: '角色权限', perm: 'role:manage' },
]

/** 是否 PC 环境（H5 且视口宽度 >= 992） */
export function isPC() {
  // #ifdef H5
  return typeof window !== 'undefined' && window.innerWidth >= 992
  // #endif
  // #ifndef H5
  return false
  // #endif
}

/** 当前管理员是否拥有某权限 */
export function hasPermission(key) {
  const info = getAdminInfo()
  if (!info) return false
  if (info.role_key === 'super') return true
  return Array.isArray(info.permissions) && info.permissions.includes(key)
}

/** 依据权限过滤出可见菜单 */
export function visibleMenu() {
  return MENU.filter((m) => hasPermission(m.perm))
}
```

**Step 2: 请求封装增强** `frontend/src/utils/adminRequest.js`
新增管理员信息存取，并让 `toLogin` 一并清理：
```js
const ADMIN_INFO_KEY = 'admin_info'

export function getAdminInfo() {
  return uni.getStorageSync(ADMIN_INFO_KEY) || null
}
export function setAdminInfo(info) {
  uni.setStorageSync(ADMIN_INFO_KEY, info)
}
export function clearAdminInfo() {
  uni.removeStorageSync(ADMIN_INFO_KEY)
}
```
并把原 `toLogin()` 改为同时 `clearAdminInfo()`。

---

## Task 9：PC 布局 shell 页面

**Files:**
- Create: `frontend/src/pages/admin-console/index.vue`
- Modify: `frontend/src/pages.json`（新增 `pages/admin-console/index`；移除 `pages/admin-console/users`、`pages/admin-console/usage` 两条）
- Delete: `frontend/src/pages/admin-console/users.vue`、`frontend/src/pages/admin-console/usage.vue`

**Step 1: shell 页面** `frontend/src/pages/admin-console/index.vue`
要点（完整实现）：
- PC 布局：左固定侧栏（宽 220px，菜单项）+ 右内容区（顶栏显示昵称/退出 + 组件容器）。
- `onLoad`：`isPC()` 为假 → 显示「请使用电脑浏览器访问管理后台」并阻断；无 `admin_token` → `redirectTo` 登录页。
- 拉取 `GET /api/v1/admin/me` → `setAdminInfo(info)` → 依据 `visibleMenu()` 渲染菜单，默认选中第一项。
- 内容区用 `component :is` 切换 `Dashboard/Users/Usage/Admins/Roles` 五个模块组件。
- 退出：`clearAdminToken(); clearAdminInfo(); redirectTo` 登录页。
```vue
<template>
  <view class="pc-root">
    <!-- 非 PC / 非 H5 拦截 -->
    <view class="block" v-if="blocked">
      <text class="block-title">请在电脑浏览器访问管理后台</text>
      <text class="block-desc">管理后台仅支持 PC 端使用</text>
    </view>

    <template v-else>
      <view class="sidebar">
        <text class="brand">潮汕人格 · 管理后台</text>
        <view
          v-for="m in menu"
          :key="m.key"
          :class="['nav', current === m.key ? 'nav-active' : '']"
          @tap="current = m.key"
        >
          {{ m.label }}
        </view>
      </view>

      <view class="main">
        <view class="topbar">
          <text class="crumb">{{ currentLabel }}</text>
          <view class="user">
            <text class="u-name">{{ info.nickname || info.username }}</text>
            <button class="logout" @tap="logout">退出登录</button>
          </view>
        </view>
        <view class="content">
          <component :is="currentComp" />
        </view>
      </view>
    </template>
  </view>
</template>

<script setup>
import { ref, computed, shallowRef } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { adminRequest, getAdminToken, setAdminInfo, getAdminInfo, clearAdminToken, clearAdminInfo } from '@/utils/adminRequest.js'
import { isPC, visibleMenu } from '@/utils/adminGuard.js'
import Dashboard from './modules/DashboardModule.vue'
import Users from './modules/UsersModule.vue'
import Usage from './modules/UsageModule.vue'
import Admins from './modules/AdminsModule.vue'
import Roles from './modules/RolesModule.vue'

const blocked = ref(false)
const menu = ref([])
const current = ref('')
const info = ref(getAdminInfo() || {})
const comps = { dashboard: shallowRef(Dashboard), users: shallowRef(Users), usage: shallowRef(Usage), admins: shallowRef(Admins), roles: shallowRef(Roles) }

const currentComp = computed(() => comps[current.value]?.value || Dashboard)
const currentLabel = computed(() => menu.value.find((m) => m.key === current.value)?.label || '')

onLoad(async () => {
  if (!isPC()) {
    blocked.value = true
    return
  }
  if (!getAdminToken()) {
    uni.redirectTo({ url: '/pages/admin-login/admin-login' })
    return
  }
  try {
    const res = await adminRequest('/api/v1/admin/me')
    if (res.code === 0) {
      info.value = res.data
      setAdminInfo(res.data)
    }
  } catch (e) {
    return
  }
  menu.value = visibleMenu()
  if (!menu.value.length) {
    uni.showToast({ title: '无可用权限', icon: 'none' })
    return
  }
  current.value = menu.value[0].key
})

function logout() {
  clearAdminToken()
  clearAdminInfo()
  uni.redirectTo({ url: '/pages/admin-login/admin-login' })
}
</script>

<style scoped>
.pc-root { display: flex; height: 100vh; background: #f1f5f9; }
.sidebar { width: 220px; background: #0f172a; padding: 24px 0; display: flex; flex-direction: column; }
.brand { color: #e2e8f0; font-size: 16px; font-weight: 600; padding: 0 20px 24px; }
.nav { color: #cbd5e1; font-size: 14px; padding: 12px 20px; cursor: pointer; }
.nav:hover { background: #1e293b; }
.nav-active { background: #0ea5a4; color: #fff; }
.main { flex: 1; display: flex; flex-direction: column; min-width: 0; }
.topbar { height: 56px; background: #fff; display: flex; align-items: center; justify-content: space-between; padding: 0 24px; box-shadow: 0 1px 2px rgba(0,0,0,.05); }
.crumb { font-size: 15px; font-weight: 600; color: #0f172a; }
.user { display: flex; align-items: center; gap: 16px; }
.u-name { font-size: 13px; color: #334155; }
.logout { font-size: 12px; color: #0ea5a4; background: #fff; border: 1px solid #0ea5a4; border-radius: 6px; padding: 4px 12px; margin: 0; }
.content { flex: 1; overflow: auto; padding: 24px; }
.block { flex: 1; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 12px; }
.block-title { font-size: 20px; font-weight: 600; color: #0f172a; }
.block-desc { font-size: 14px; color: #64748b; }
</style>
```

**Step 2: pages.json 调整**
删除 `pages/admin-console/users`、`pages/admin-console/usage` 两条，新增：
```json
    {
      "path": "pages/admin-console/index",
      "style": {
        "navigationBarTitleText": "管理后台",
        "navigationStyle": "custom"
      }
    }
```

**Step 3: 删除旧页面**
删除 `frontend/src/pages/admin-console/users.vue`、`frontend/src/pages/admin-console/usage.vue`（内容迁入 Task 11/12 模块）。

---

## Task 10：概览模块

**Files:**
- Create: `frontend/src/pages/admin-console/modules/DashboardModule.vue`

**Step 1: 实现**
要点：加载 `GET /api/v1/admin/dashboard`；顶部 6 张指标卡（用户总数/今日新增/测评总数/合盘总数/AI 调用次数/AI 花费）；下方「近 7 天新增用户」简单条形列表。样式用 PC 卡片网格（`display:grid`）。
```vue
<template>
  <view class="grid">
    <view class="card" v-for="c in cards" :key="c.label">
      <text class="label">{{ c.label }}</text>
      <text class="value">{{ c.value }}</text>
    </view>

    <view class="panel">
      <text class="panel-title">近 7 天新增用户</text>
      <view class="bar-row" v-for="d in growth" :key="d.date">
        <text class="bar-date">{{ d.date }}</text>
        <view class="bar"><view class="bar-in" :style="{ width: barW(d.count) }"></view></view>
        <text class="bar-num">{{ d.count }}</text>
      </view>
      <text class="empty" v-if="!growth.length">暂无数据</text>
    </view>
  </view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { adminRequest } from '@/utils/adminRequest.js'

const data = ref({})
const growth = ref([])

const cards = computed(() => [
  { label: '用户总数', value: data.value.total_users ?? '-' },
  { label: '今日新增', value: data.value.today_users ?? '-' },
  { label: '测评总数', value: data.value.total_assessments ?? '-' },
  { label: '合盘总数', value: data.value.total_relations ?? '-' },
  { label: 'AI 调用次数', value: data.value.ai?.requests ?? '-' },
  { label: 'AI 预估花费(¥)', value: Number(data.value.ai?.cost_yuan || 0).toFixed(4) },
])

const maxCount = computed(() => Math.max(1, ...growth.value.map((d) => d.count)))
function barW(n) {
  return `${Math.round((n / maxCount.value) * 100)}%`
}

async function load() {
  const res = await adminRequest('/api/v1/admin/dashboard')
  if (res.code === 0) {
    data.value = res.data
    growth.value = res.data.user_growth_7d || []
  }
}
load()
</script>

<style scoped>
.grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 16px; }
.card { background: #fff; border-radius: 10px; padding: 20px; display: flex; flex-direction: column; gap: 8px; }
.label { font-size: 13px; color: #64748b; }
.value { font-size: 26px; font-weight: 600; color: #0f172a; }
.panel { grid-column: 1 / -1; background: #fff; border-radius: 10px; padding: 20px; }
.panel-title { font-size: 15px; font-weight: 600; color: #0f172a; display: block; margin-bottom: 16px; }
.bar-row { display: flex; align-items: center; gap: 12px; margin-bottom: 10px; }
.bar-date { width: 100px; font-size: 13px; color: #64748b; }
.bar { flex: 1; height: 14px; background: #f1f5f9; border-radius: 7px; overflow: hidden; }
.bar-in { height: 100%; background: #0ea5a4; }
.bar-num { width: 48px; text-align: right; font-size: 13px; color: #334155; }
.empty { font-size: 13px; color: #94a3b8; }
</style>
```

---

## Task 11：用户管理模块（迁移）

**Files:**
- Create: `frontend/src/pages/admin-console/modules/UsersModule.vue`

**Step 1: 实现**
将原 `pages/admin-console/users.vue` 的逻辑迁为模块组件：保留搜索、分页、详情弹层；去掉移动端样式与「AI 用量」跳转按钮（改由侧栏切换）；样式改为 PC 表格（`table` 或 grid 行）。逻辑与接口（`/api/v1/admin/users`、`/api/v1/admin/users/:id`）不变。

---

## Task 12：AI 用量模块（迁移）

**Files:**
- Create: `frontend/src/pages/admin-console/modules/UsageModule.vue`

**Step 1: 实现**
将原 `pages/admin-console/usage.vue` 迁为模块组件：顶部汇总卡（调用次数/总 Token/花费）+ 按用户汇总列表；接口 `/api/v1/admin/usage/summary` 不变；样式改 PC 表格。

---

## Task 13：管理员账号 + 角色权限模块

**Files:**
- Create: `frontend/src/pages/admin-console/modules/AdminsModule.vue`
- Create: `frontend/src/pages/admin-console/modules/RolesModule.vue`

**Step 1: AdminsModule.vue**
- 列表 `/api/v1/admin/admins`；新建（账号/密码/昵称/角色下拉，角色来自 `/api/v1/admin/roles`）；编辑（昵称/角色/状态）；重置密码；删除。
- 前端二次约束：不允许操作自己（按 `getAdminInfo().id` 判断，禁用按钮）。

**Step 2: RolesModule.vue**
- 列表 `/api/v1/admin/roles`；权限目录 `/api/v1/admin/permissions`；新建/编辑角色（名称 + 权限多选）；内置角色禁用删除；`super` 角色权限只读。

---

## Task 14：登录页适配 + 构建验证

**Files:**
- Modify: `frontend/src/pages/admin-login/admin-login.vue`

**Step 1: 适配**
- 登录成功后：`setAdminToken(body.data.token)`；调用 `GET /api/v1/admin/me` 拿 `permissions` → `setAdminInfo`；`redirectTo('/pages/admin-console/index')`。
- 加 PC 守卫：`isPC()` 为假 → 显示「请在电脑端访问」，隐藏表单。

**Step 2: 构建**
Run: `npm run build:h5`
Expected: `Build complete`，exit 0。

---

## Task 15：端到端验收

**Step 1: 后端**
Run: `cd backend; gofmt -l .; go build ./...; go test ./...`
Expected: 无输出 / exit 0。

**Step 2: 前端**
Run: `cd frontend; npm run build:h5`
Expected: `Build complete`。

**Step 3: 本地联调**
- PC 浏览器打开 `/pages/admin-login/admin-login`，用 `admin / ChangeMe_123456` 登录 → 进入 PC 后台，左侧显示全部菜单。
- 概览/用户/AI 用量数据正常。
- 新建 `viewer` 角色管理员 → 用其登录，左侧仅显示「概览/用户管理/AI 用量」，无「管理员账号/角色权限」。
- 用 `viewer` token 直接请求 `/api/v1/admin/admins` → 403。
- 缩小浏览器窗口 < 992px → 显示「请在电脑端访问」。

**Step 4: 合并/推送**（需用户确认后执行）
```bash
git checkout main
git merge --no-ff feat/admin-console
git push origin main
```

---

## 五、验收清单
- [ ] 非 PC（宽度 < 992 / 非 H5）访问管理页面被拦截并提示
- [ ] 无 `admin_token` 访问管理页面跳转登录页
- [ ] C 端 token（`role=user`）访问管理接口返回 403
- [ ] 管理员 JWT 含 `role=admin` 与 `admin_role`，不含 `user_id`
- [ ] 无权限的接口返回 403，前端按权限隐藏菜单/按钮
- [ ] 禁止删除/停用自己；禁止删除最后一个 `super`
- [ ] 内置角色不可删除；`super` 权限不可被修改为空
- [ ] `go test ./...` 与 `npm run build:h5` 均通过
- [ ] 无新增前端运行时依赖

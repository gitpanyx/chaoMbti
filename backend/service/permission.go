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
	{Key: "eval:manage", Name: "AI 评测管理", Group: "AI"},
	{Key: "quota:manage", Name: "额度策略管理", Group: "AI"},
	{Key: "record:read", Name: "测评 / 合盘记录查看", Group: "内容"},
	{Key: "api:manage", Name: "接口管理", Group: "内容"},
	{Key: "content:manage", Name: "内容配置管理", Group: "内容"},
	{Key: "admin:manage", Name: "管理员账号管理", Group: "权限"},
	{Key: "role:manage", Name: "角色权限管理", Group: "权限"},
	{Key: "dev:access", Name: "开发者模式", Group: "权限"},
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

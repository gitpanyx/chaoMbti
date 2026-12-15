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

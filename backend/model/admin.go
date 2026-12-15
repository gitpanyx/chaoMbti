// Package model 后台管理员账号模型定义
package model

import "time"

// Admin 后台管理员账号（与 C 端 users 表完全隔离）
type Admin struct {
	ID           uint       `gorm:"primarykey" json:"id"`
	Username     string     `gorm:"size:64;uniqueIndex;not null" json:"username"`
	PasswordHash string     `gorm:"size:100;not null" json:"-"`
	Nickname     string     `gorm:"size:64" json:"nickname"`
	RoleKey      string     `gorm:"size:64;default:viewer" json:"role_key"` // 关联 roles.key
	Status       int        `gorm:"default:1" json:"status"`                // 1=启用 0=停用
	LastLoginAt  *time.Time `json:"last_login_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

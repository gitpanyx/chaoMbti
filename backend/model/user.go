// Package model 用户模型定义
package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型，映射微信小程序用户数据
type User struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	OpenID    *string        `gorm:"uniqueIndex;size:64" json:"open_id,omitempty"` // 微信 OpenID
	GuestID   *string        `gorm:"uniqueIndex;size:64" json:"-"`
	Phone     *string        `gorm:"uniqueIndex;size:20" json:"phone,omitempty"` // 验证后的手机号
	Nickname  string         `gorm:"size:64" json:"nickname"`
	Avatar    string         `gorm:"size:512" json:"avatar"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // 软删除标记（JSON 序列化时忽略）
}

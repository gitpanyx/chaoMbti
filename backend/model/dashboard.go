// Package model 仪表盘相关模型
package model

import (
	"time"
)

// DashboardStat 仪表盘统计项（key-value 结构，如 today_visits → "1286"）
type DashboardStat struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	StatKey   string    `gorm:"uniqueIndex;size:64;not null" json:"stat_key"` // 统计项键名
	StatValue string    `gorm:"size:255;not null" json:"stat_value"`          // 统计项数值
	UpdatedAt time.Time `json:"updated_at"`
}

// ActivityLog 活动日志，记录系统中的用户操作事件
type ActivityLog struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Title     string    `gorm:"size:512;not null" json:"title"` // 活动描述
	CreatedAt time.Time `json:"created_at"`
}

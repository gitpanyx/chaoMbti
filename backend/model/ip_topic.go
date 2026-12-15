// Package model 活头仔话题模型定义
package model

import "time"

// IPTopic 活头仔多主题对话话题（原来自 ip.config.json，现可后台维护）
type IPTopic struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	TopicKey    string    `gorm:"size:64;uniqueIndex;not null" json:"topic_key"` // 话题标识，如 chat/history/dialect/tea
	Name        string    `gorm:"size:128" json:"name"`                          // 展示名
	Description string    `gorm:"type:text" json:"description"`                  // 一句话介绍
	Intro       string    `gorm:"type:text" json:"intro"`                        // 注入 Prompt 的角色/任务设定
	Placeholder string    `gorm:"size:255" json:"placeholder"`                   // 输入框占位
	Greeting    string    `gorm:"type:text" json:"greeting"`                     // 首次进入招呼语
	Sort        int       `gorm:"default:0" json:"sort"`                         // 展示顺序
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

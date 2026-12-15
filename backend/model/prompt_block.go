// Package model AI 提示词片段模型定义
package model

import "time"

// PromptBlock 可后台编辑的 AI 提示词片段（原硬编码在 config/prompts.go 的构建函数中）
type PromptBlock struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	BlockKey    string    `gorm:"size:64;uniqueIndex;not null" json:"block_key"` // 片段标识，如 persona_intro
	Name        string    `gorm:"size:128" json:"name"`                          // 展示名
	Description string    `gorm:"type:text" json:"description"`                  // 用途说明
	Content     string    `gorm:"type:text" json:"content"`                      // 提示词正文
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

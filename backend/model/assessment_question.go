// Package model 测评题目模型定义
package model

import "time"

// AssessmentQuestion 测评题目（题干 + 三个选项，原硬编码在 config/prompts.go）
type AssessmentQuestion struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Seq       int       `gorm:"uniqueIndex;not null" json:"seq"` // 题号下标（0 起），与前端答案索引对应
	Question  string    `gorm:"type:text" json:"question"`       // 题干
	OptionA   string    `gorm:"type:text" json:"option_a"`       // A 选项
	OptionB   string    `gorm:"type:text" json:"option_b"`       // B 选项
	OptionC   string    `gorm:"type:text" json:"option_c"`       // C 选项（第三选项，可为空）
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

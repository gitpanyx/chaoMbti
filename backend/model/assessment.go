// Package model 潮汕人格测评记录模型定义
package model

import "time"

// Assessment 一次潮汕人格测评的结果记录（用于「我的人格档案」持久化）
type Assessment struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`     // 所属用户
	Label     string    `gorm:"size:32" json:"label"`     // 主类型 key，如「咸涩佬」
	Name      string    `gorm:"size:128" json:"name"`     // 主类型展示名（含方言读音）
	Secondary string    `gorm:"size:32" json:"secondary"` // 次类型 key
	Scores    string    `gorm:"type:text" json:"scores"`  // 各人格维度得分（JSON）
	Answers   string    `gorm:"type:text" json:"answers"` // 15 题作答（JSON）
	CreatedAt time.Time `json:"created_at"`
}

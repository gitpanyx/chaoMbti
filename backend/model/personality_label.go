// Package model 潮汕人格标签模型定义
package model

import "time"

// PersonalityLabel 潮汕人格标签（原硬编码在 config/prompts.go，现可后台维护）
type PersonalityLabel struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	LabelKey    string    `gorm:"size:64;uniqueIndex;not null" json:"label_key"` // 标签标识，如「咸涩佬」
	Name        string    `gorm:"size:255" json:"name"`                          // 展示名
	Description string    `gorm:"type:text" json:"description"`                  // 性格描述
	Scene       string    `gorm:"type:text" json:"scene"`                        // 典型潮汕场景
	Traits      string    `gorm:"type:text" json:"traits"`                       // 核心特质
	Advice      string    `gorm:"type:text" json:"advice"`                       // 生活建议
	Sort        int       `gorm:"default:0" json:"sort"`                         // 展示顺序
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Package model 人格合盘记录模型定义
package model

import "time"

// Relation 两人「人格合盘」结果记录
type Relation struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	UserID       uint      `gorm:"index" json:"user_id"`         // 发起用户
	MyLabel      string    `gorm:"size:32" json:"my_label"`      // 我方人格 key
	PartnerLabel string    `gorm:"size:32" json:"partner_label"` // 对方人格 key
	Score        int       `json:"score"`                        // 契合度 0-100
	Title        string    `gorm:"size:64" json:"title"`         // 合盘标题
	Comment      string    `gorm:"type:text" json:"comment"`     // 潮汕式点评
	CreatedAt    time.Time `json:"created_at"`
}

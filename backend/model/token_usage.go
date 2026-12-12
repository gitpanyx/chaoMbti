// Package model 大模型 token 用量与成本记录模型定义
package model

import "time"

// TokenUsage 按「身份 + 日期」聚合的 AI 用量记录，用于每用户每日预算控制。
// 身份 UserKey 形如 "u:1"（登录用户）或 "ip:1.2.3.4"（未登录按 IP）。
type TokenUsage struct {
	ID               uint      `gorm:"primarykey" json:"id"`
	UserKey          string    `gorm:"size:128;uniqueIndex:idx_key_date" json:"user_key"` // 身份键
	Date             string    `gorm:"size:10;uniqueIndex:idx_key_date" json:"date"`      // 日期 2006-01-02
	PromptTokens     int64     `json:"prompt_tokens"`                                     // 累计输入 token
	CompletionTokens int64     `json:"completion_tokens"`                                 // 累计输出 token
	TotalTokens      int64     `json:"total_tokens"`                                      // 累计总 token
	CostYuan         float64   `json:"cost_yuan"`                                         // 累计预估花费（元）
	Requests         int       `json:"requests"`                                          // 累计请求次数
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

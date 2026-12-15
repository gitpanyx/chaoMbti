// Package model AI 额度策略模型定义（管理后台可配置，单行记录）
package model

import "time"

// QuotaPolicy AI 额度与限流策略，全局仅一行（ID=1），可由管理后台在线调整。
// 未设置时以 config.AI 的环境变量默认值初始化。
type QuotaPolicy struct {
	ID                uint      `gorm:"primarykey" json:"id"`
	DailyBudgetYuan   float64   `json:"daily_budget_yuan"`            // 每身份每日预算（元），超过则限流
	DegradeRatio      float64   `json:"degrade_ratio"`                // 达到预算的该比例后开始降级（0~1）
	DegradedMaxTokens int       `json:"degraded_max_tokens"`          // 降级后输出 token 上限
	DegradeModel      string    `gorm:"size:64" json:"degrade_model"` // 降级模型名（为空则不换模型）
	RateLimitPerMin   int       `json:"rate_limit_per_min"`           // 每身份每分钟最大请求数（<=0 不限制）
	UpdatedAt         time.Time `json:"updated_at"`
}

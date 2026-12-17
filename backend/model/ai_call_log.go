// Package model AI 调用明细日志模型定义
package model

import "time"

// AICallLog 每次 AI 调用的明细记录，用于成本与性能看板。
// 注意：每日配额控制仍使用 TokenUsage 聚合表，本表只服务统计看板，按保留期清理。
type AICallLog struct {
	ID               uint      `gorm:"primarykey" json:"id"`
	UserKey          string    `gorm:"size:128;index" json:"user_key"` // 身份键：u:<id> / ip:<ip>
	Scene            string    `gorm:"size:32;index" json:"scene"`     // 场景：chat / personality_label / personality_topic
	Topic            string    `gorm:"size:64" json:"topic"`           // 话题 key（话题场景专用）
	Model            string    `gorm:"size:64" json:"model"`           // 实际使用的模型
	PromptTokens     int64     `json:"prompt_tokens"`                  // 输入 token
	CompletionTokens int64     `json:"completion_tokens"`              // 输出 token
	CostYuan         float64   `json:"cost_yuan"`                      // 预估花费（元）
	LatencyMs        int64     `json:"latency_ms"`                     // 端到端耗时（毫秒）
	TTFTMs           int64     `gorm:"column:ttft_ms" json:"ttft_ms"`  // 首字延迟（毫秒，仅流式）
	Status           string    `gorm:"size:16;index" json:"status"`    // ok / error / rate_limited
	ErrorMsg         string    `gorm:"size:255" json:"error_msg"`      // 失败原因
	Degraded         bool      `json:"degraded"`                       // 是否走了省流（降级）档
	Cached           bool      `gorm:"index" json:"cached"`            // 是否命中缓存（true=直接复用缓存，本次不消耗 token）
	CreatedAt        time.Time `gorm:"index" json:"created_at"`        // 调用时间
}

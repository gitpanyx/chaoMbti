// Package service AI 调用明细埋点与看板数据维护
package service

import (
	"log"
	"time"

	"mini-app-backend/database"
	"mini-app-backend/model"
)

// 场景常量：与看板筛选、埋点写入保持一致
const (
	SceneChat             = "chat"              // 通用对话
	ScenePersonalityLabel = "personality_label" // 人格解读（测评后）
	ScenePersonalityTopic = "personality_topic" // 话题对话
)

// 状态常量
const (
	CallStatusOK          = "ok"
	CallStatusError       = "error"
	CallStatusRateLimited = "rate_limited"
)

// callLogRetentionDays AI 调用明细保留天数，超出按天清理
const callLogRetentionDays = 30

// CallRecord 一次 AI 调用的埋点数据
type CallRecord struct {
	UserKey          string
	Scene            string
	Topic            string
	Model            string
	PromptTokens     int64
	CompletionTokens int64
	PriceIn          float64 // 输入单价（元/百万 token）
	PriceOut         float64 // 输出单价（元/百万 token）
	LatencyMs        int64
	TTFTMs           int64
	Status           string
	ErrorMsg         string
	Degraded         bool
	Cached           bool // 命中缓存：true=本次未调用大模型、不消耗 token
}

// LogAICall 写入一条 AI 调用明细。任何失败只记日志，不影响主流程。
func LogAICall(r CallRecord) {
	if database.DB == nil {
		return
	}
	if r.UserKey == "" {
		r.UserKey = "unknown"
	}
	if r.Status == "" {
		r.Status = CallStatusOK
	}
	cost := float64(r.PromptTokens)/1e6*r.PriceIn + float64(r.CompletionTokens)/1e6*r.PriceOut
	row := model.AICallLog{
		UserKey:          r.UserKey,
		Scene:            r.Scene,
		Topic:            r.Topic,
		Model:            r.Model,
		PromptTokens:     r.PromptTokens,
		CompletionTokens: r.CompletionTokens,
		CostYuan:         cost,
		LatencyMs:        r.LatencyMs,
		TTFTMs:           r.TTFTMs,
		Status:           r.Status,
		ErrorMsg:         truncateRunes(r.ErrorMsg, 250),
		Degraded:         r.Degraded,
		Cached:           r.Cached,
	}
	if err := database.DB.Create(&row).Error; err != nil {
		log.Printf("记录 AI 调用明细失败: %v", err)
	}
}

// StartAICallLogRetention 启动调用明细的保留期清理（启动时先清一次，之后每 6 小时一次）
func StartAICallLogRetention() {
	cleanupAICallLogs()
	go func() {
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			cleanupAICallLogs()
		}
	}()
}

// cleanupAICallLogs 删除超过保留期的调用明细
func cleanupAICallLogs() {
	if database.DB == nil {
		return
	}
	deadline := time.Now().AddDate(0, 0, -callLogRetentionDays)
	res := database.DB.Where("created_at < ?", deadline).Delete(&model.AICallLog{})
	if res.Error != nil {
		log.Printf("清理 AI 调用明细失败: %v", res.Error)
		return
	}
	if res.RowsAffected > 0 {
		log.Printf("已清理 %d 条超过 %d 天的 AI 调用明细", res.RowsAffected, callLogRetentionDays)
	}
}

// truncateRunes 按字符数截断，避免多字节字符被截半
func truncateRunes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

// Package model 多模态识别结果缓存模型定义
package model

import "time"

// RecognitionCache 多模态识别结果缓存。
// 同一图片（按内容 sha256）或同一识别文本 + 话题命中时直接复用，节省 token。
type RecognitionCache struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Kind      string    `gorm:"size:16;not null;uniqueIndex:uk_kind_key" json:"kind"`      // ocr / reply
	CacheKey  string    `gorm:"size:64;not null;uniqueIndex:uk_kind_key" json:"cache_key"` // sha256 十六进制摘要
	Content   string    `gorm:"type:text" json:"content"`                                  // 识别文本 / 回复文本
	Provider  string    `gorm:"size:32" json:"provider"`                                   // 来源标记（deepseek / mock / cache）
	Hits      int64     `json:"hits"`                                                      // 命中次数
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

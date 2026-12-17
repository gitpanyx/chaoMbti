// Package service 多模态识别结果缓存读写。
// 目的：同一图片（按内容 sha256）或同一识别文本 + 话题重复提问时复用上次结果，节省 token。
package service

import (
	"crypto/sha256"
	"encoding/hex"
	"log"

	"mini-app-backend/database"
	"mini-app-backend/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 缓存种类
const (
	CacheKindOCR   = "ocr"   // 图片取字结果，key = 图片内容 sha256
	CacheKindReply = "reply" // 命中识别文本 + 话题的 agent 回复，key = 组合内容 sha256
)

// Sha256Hex 计算字符串内容的 sha256 十六进制摘要
func Sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// Sha256HexBytes 计算字节内容的 sha256 十六进制摘要（用于图片去重）
func Sha256HexBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// GetCache 读取缓存：命中返回内容、来源标识与 true，并累加命中次数。
// 未命中或出错一律返回 ok=false，不影响主流程。
func GetCache(kind, key string) (content, provider string, ok bool) {
	if database.DB == nil || key == "" {
		return "", "", false
	}
	var row model.RecognitionCache
	if err := database.DB.Where("kind = ? AND cache_key = ?", kind, key).First(&row).Error; err != nil {
		return "", "", false
	}
	database.DB.Model(&model.RecognitionCache{}).Where("id = ?", row.ID).
		UpdateColumn("hits", gorm.Expr("hits + 1"))
	return row.Content, row.Provider, true
}

// SetCache 写入缓存：按 (kind, cache_key) 唯一键 upsert，已存在则刷新内容与来源，保留命中次数。
func SetCache(kind, key, content, provider string) {
	if database.DB == nil || key == "" || content == "" {
		return
	}
	row := model.RecognitionCache{Kind: kind, CacheKey: key, Content: content, Provider: provider}
	err := database.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "kind"}, {Name: "cache_key"}},
		DoUpdates: clause.AssignmentColumns([]string{"content", "provider"}),
	}).Create(&row).Error
	if err != nil {
		log.Printf("写入识别缓存失败: %v", err)
	}
}

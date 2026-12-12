// Package controller 人格鉴定 AI 聊天控制器
package controller

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"mini-app-backend/config"
	"mini-app-backend/service"

	"github.com/gin-gonic/gin"
)

// PersonalityChatRequest 人格聊天请求
type PersonalityChatRequest struct {
	Label    string                     `json:"label"` // 人格类型（测评后解读时传）
	Topic    string                     `json:"topic"` // 茶铺话题（无测评时传，如 chat/history/dialect/tea）
	Answers  []config.PersonalityAnswer `json:"answers"`
	Scores   map[string]int             `json:"scores"`
	Messages []PersonalityMessage       `json:"messages"`
	Stream   bool                       `json:"stream"`
}

// PersonalityMessage 人格聊天消息
type PersonalityMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// GetTopics 返回阿茶叔茶铺的全部话题（供前端渲染入口）
func GetTopics(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": config.AllTopicsMeta()}})
}

// HandlePersonalityChat 处理人格鉴定 / 阿茶叔茶铺的 AI 聊天
func HandlePersonalityChat(c *gin.Context) {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "DEEPSEEK_API_KEY not set"})
		return
	}

	var req PersonalityChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	if req.Label == "" && req.Topic == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: label or topic required"})
		return
	}

	cfg := config.Load()
	ai := cfg.AI

	// 每日预算校验：超出则限流，接近上限则降级
	quota := service.CheckQuota(c, cfg, ai.Model, ai.MaxTokensPersonality)
	if !quota.Allowed {
		c.JSON(http.StatusTooManyRequests, gin.H{
			"code": 429,
			"msg":  "今日 AI 额度已用完，明天再来吧～",
			"data": gin.H{"used": quota.Used, "budget": quota.Budget},
		})
		return
	}

	// 构建系统 Prompt：有 label 走人格解读，否则走茶铺话题
	var systemPrompt string
	if req.Label != "" {
		systemPrompt = config.BuildPersonalitySystemPrompt(req.Label, req.Answers, req.Scores)
	} else {
		systemPrompt = config.BuildTopicSystemPrompt(req.Topic)
	}

	// 组装消息：system + 最近历史（截断以节省 token）
	messages := []ChatMessage{
		{Role: "system", Content: systemPrompt},
	}
	history := make([]ChatMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		history = append(history, ChatMessage{Role: m.Role, Content: m.Content})
	}
	messages = append(messages, truncateHistory(history, ai.HistoryLimit)...)

	dsReq := deepSeekRequest{
		Model:     quota.Model,
		Messages:  messages,
		Stream:    req.Stream,
		MaxTokens: quota.MaxTokens,
		Thinking:  &thinkingCfg{Type: "disabled"},
	}
	if req.Stream {
		dsReq.StreamOptions = &streamOptions{IncludeUsage: true}
	}

	body, err := json.Marshal(dsReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to marshal request"})
		return
	}

	httpReq, err := http.NewRequest("POST", ai.BaseURL, bytes.NewReader(body))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request"})
		return
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	if req.Stream {
		httpReq.Header.Set("Accept", "text/event-stream")
	}

	client := &http.Client{Timeout: 180 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to reach DeepSeek API: " + err.Error()})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		log.Printf("DeepSeek API error (status %d): %s", resp.StatusCode, string(respBody))
		c.JSON(http.StatusBadGateway, gin.H{
			"error":  "DeepSeek API returned an error",
			"detail": string(respBody),
		})
		return
	}

	// 读取响应并捕获 token 用量
	var promptTokens, completionTokens int64
	if req.Stream {
		promptTokens, completionTokens = handleStreamResponse(c, resp.Body)
	} else {
		promptTokens, completionTokens = handleNonStreamResponse(c, resp.Body)
	}

	// 记录用量与预估成本，用于每日预算控制
	if promptTokens+completionTokens > 0 {
		priceIn, priceOut := ai.PriceFor(quota.Model)
		service.RecordUsage(service.IdentityKey(c), promptTokens, completionTokens, priceIn, priceOut)
	}
}

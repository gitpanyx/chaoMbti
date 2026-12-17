// Package controller 人格鉴定 AI 聊天控制器
package controller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"mini-app-backend/config"
	"mini-app-backend/service"

	"github.com/gin-gonic/gin"
)

// PersonalityChatRequest 人格聊天请求
type PersonalityChatRequest struct {
	Label    string                     `json:"label"` // 人格类型（测评后解读时传）
	Topic    string                     `json:"topic"` // 话题 key（无测评时传，如 chat/history/dialect/tea）
	Answers  []config.PersonalityAnswer `json:"answers"`
	Scores   map[string]int             `json:"scores"`
	Messages []PersonalityMessage       `json:"messages"`
	Stream   bool                       `json:"stream"`
	Source   string                     `json:"source"` // 多模态来源：image（图片取字）/ voice（语音转写），用于追加理解与建议指令
}

// PersonalityMessage 人格聊天消息
type PersonalityMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// GetTopics 返回活头仔的全部话题（供前端渲染入口）
func GetTopics(c *gin.Context) {
	snapshot := service.IPContentSnapshot()
	list := make([]gin.H, 0, len(snapshot.Topics))
	for _, t := range snapshot.Topics {
		list = append(list, gin.H{"key": t.TopicKey, "name": t.Name, "desc": t.Description})
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": list}})
}

// HandlePersonalityChat 处理人格鉴定 / 活头仔的 AI 聊天
func HandlePersonalityChat(c *gin.Context) {
	start := time.Now()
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
	userKey := service.IdentityKey(c)

	// 埋点场景：有 label 走人格解读，否则走话题
	scene := service.ScenePersonalityLabel
	topicKey := ""
	if req.Label == "" {
		scene = service.ScenePersonalityTopic
		topicKey = req.Topic
	}

	// 多模态回复缓存：同一识别文本 + 同一话题（图片取字 / 语音转写）直接回放上次回复，省 token。
	// 命中时既不调用大模型也不占用当日额度（本次不消耗 token）。
	replyKey := buildReplyCacheKey(req)
	if replyKey != "" {
		if reply, _, ok := service.GetCache(service.CacheKindReply, replyKey); ok {
			service.LogAICall(service.CallRecord{
				UserKey: userKey, Scene: scene, Topic: topicKey, Model: ai.Model,
				Status:    service.CallStatusOK, Cached: true,
				LatencyMs: time.Since(start).Milliseconds(),
			})
			replayCachedReply(c, req.Stream, reply)
			return
		}
	}

	// 每日预算校验：超出则限流，接近上限则降级
	quota := service.CheckQuota(c, cfg, ai.Model, ai.MaxTokensPersonality)
	if !quota.Allowed {
		service.LogAICall(service.CallRecord{
			UserKey: userKey, Scene: scene, Topic: topicKey, Model: quota.Model,
			Status:    service.CallStatusRateLimited,
			LatencyMs: time.Since(start).Milliseconds(),
		})
		c.JSON(http.StatusTooManyRequests, gin.H{
			"code": 429,
			"msg":  "今日 AI 额度已用完，明天再来吧～",
			"data": gin.H{"used": quota.Used, "budget": quota.Budget},
		})
		return
	}

	priceIn, priceOut := ai.PriceFor(quota.Model)

	// fail 统一记录失败埋点（错误率是看板的核心指标之一）
	fail := func(msg string) {
		service.LogAICall(service.CallRecord{
			UserKey: userKey, Scene: scene, Topic: topicKey, Model: quota.Model,
			Status: service.CallStatusError, ErrorMsg: msg,
			LatencyMs: time.Since(start).Milliseconds(), Degraded: quota.Degraded,
		})
	}

	// 构建系统 Prompt：有 label 走人格解读，否则走话题
	var systemPrompt string
	if req.Label != "" {
		systemPrompt = service.BuildPersonalitySystemPrompt(req.Label, req.Answers, req.Scores)
	} else {
		systemPrompt = service.BuildTopicSystemPrompt(req.Topic)
	}

	// 多模态来源（图片取字 / 语音转写）：追加指令，让模型先判断内容大意再结合话题给出建议或提问
	if ins := service.BuildMediaInsightInstruction(req.Source); ins != "" {
		systemPrompt += "\n" + ins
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
		fail("marshal request: " + err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to marshal request"})
		return
	}

	httpReq, err := http.NewRequest("POST", ai.BaseURL, bytes.NewReader(body))
	if err != nil {
		fail("create request: " + err.Error())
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
		fail("reach DeepSeek API: " + err.Error())
		c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to reach DeepSeek API: " + err.Error()})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		log.Printf("DeepSeek API error (status %d): %s", resp.StatusCode, string(respBody))
		fail(fmt.Sprintf("DeepSeek status %d: %s", resp.StatusCode, string(respBody)))
		c.JSON(http.StatusBadGateway, gin.H{
			"error":  "DeepSeek API returned an error",
			"detail": string(respBody),
		})
		return
	}

	// 读取响应并捕获 token 用量、首字延迟与完整正文
	var promptTokens, completionTokens, ttftMs int64
	var content string
	if req.Stream {
		promptTokens, completionTokens, ttftMs, content = handleStreamResponse(c, resp.Body)
	} else {
		promptTokens, completionTokens, content = handleNonStreamResponse(c, resp.Body)
	}

	// 缓存本次多模态回复，供同图 / 同文重复提问时直接复用（省 token）
	if replyKey != "" && content != "" {
		service.SetCache(service.CacheKindReply, replyKey, content, "deepseek")
	}

	// 记录用量与预估成本，用于每日预算控制
	if promptTokens+completionTokens > 0 {
		service.RecordUsage(userKey, promptTokens, completionTokens, priceIn, priceOut)
	}

	// 看板埋点：成功调用
	service.LogAICall(service.CallRecord{
		UserKey: userKey, Scene: scene, Topic: topicKey, Model: quota.Model,
		PromptTokens: promptTokens, CompletionTokens: completionTokens,
		PriceIn: priceIn, PriceOut: priceOut,
		LatencyMs: time.Since(start).Milliseconds(), TTFTMs: ttftMs,
		Status: service.CallStatusOK, Degraded: quota.Degraded,
	})
}

// buildReplyCacheKey 生成多模态回复缓存键：
// 仅当来源为图片取字 / 语音转写（source 非空）时启用；键由来源 + 话题 + 人格标签 + 本条识别文本组成。
// 用户在确认弹窗里若修改过识别文本，键会随之变化，从而自然绕过旧缓存。
func buildReplyCacheKey(req PersonalityChatRequest) string {
	if req.Source == "" {
		return ""
	}
	lastUser := ""
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == "user" {
			lastUser = req.Messages[i].Content
			break
		}
	}
	if strings.TrimSpace(lastUser) == "" {
		return ""
	}
	return service.Sha256Hex(strings.Join([]string{req.Source, req.Topic, req.Label, lastUser}, "\x1f"))
}

// replayCachedReply 把缓存的回复按原协议回放给前端（流式走 NDJSON，非流式走 JSON），
// 并在响应中标记 cached=true，表明本次数据来自缓存、未消耗 token。
func replayCachedReply(c *gin.Context, stream bool, text string) {
	if !stream {
		c.JSON(http.StatusOK, gin.H{
			"cached": true,
			"choices": []gin.H{
				{"message": gin.H{"content": text, "reasoning_content": ""}},
			},
		})
		return
	}

	c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	c.Writer.WriteHeader(http.StatusOK)

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		return
	}
	encoder := json.NewEncoder(c.Writer)
	encoder.Encode(streamChunk{C: text})
	flusher.Flush()
	encoder.Encode(streamChunk{Done: true, Cached: true})
	flusher.Flush()
}

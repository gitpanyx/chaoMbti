// Package controller Chat 控制器，处理与 DeepSeek API 的聊天代理请求
package controller

import (
	"bufio"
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

// ChatRequest 前端发送的聊天请求体
type ChatRequest struct {
	Messages     []ChatMessage `json:"messages" binding:"required"`
	Stream       bool          `json:"stream"`
	DeepThinking bool          `json:"deep_thinking"`
}

// ChatMessage 单条消息
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// deepSeekRequest DeepSeek API 请求体
type deepSeekRequest struct {
	Model         string         `json:"model"`
	Messages      []ChatMessage  `json:"messages"`
	Stream        bool           `json:"stream"`
	Thinking      *thinkingCfg   `json:"thinking,omitempty"`
	MaxTokens     int            `json:"max_tokens,omitempty"`
	StreamOptions *streamOptions `json:"stream_options,omitempty"`
}

// thinkingCfg 思考模式配置
type thinkingCfg struct {
	Type string `json:"type"`
}

// streamOptions 流式可选参数（include_usage 用于让流式响应回传 token 用量）
type streamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

// usageInfo DeepSeek 返回的 token 用量
type usageInfo struct {
	PromptTokens     int64 `json:"prompt_tokens"`
	CompletionTokens int64 `json:"completion_tokens"`
	TotalTokens      int64 `json:"total_tokens"`
}

// deepSeekStreamChunk DeepSeek 流式响应块
type deepSeekStreamChunk struct {
	Choices []struct {
		Delta struct {
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content"`
		} `json:"delta"`
	} `json:"choices"`
	Usage *usageInfo `json:"usage"`
}

// streamChunk 发给前端的流式数据块
type streamChunk struct {
	C      string `json:"c,omitempty"`
	R      string `json:"r,omitempty"`
	Done   bool   `json:"done,omitempty"`
	Err    string `json:"err,omitempty"`
	Cached bool   `json:"cached,omitempty"` // 命中缓存标记（done 块携带，表明本次未消耗 token）
}

// HandleChat 代理 DeepSeek API 聊天请求，支持流式和非流式两种模式
func HandleChat(c *gin.Context) {
	start := time.Now()
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "DEEPSEEK_API_KEY not set"})
		return
	}

	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	cfg := config.Load()
	ai := cfg.AI
	userKey := service.IdentityKey(c)

	// 每日预算校验：超出则限流，接近上限则降级
	quota := service.CheckQuota(c, cfg, ai.Model, ai.MaxTokensChatInt)
	if !quota.Allowed {
		service.LogAICall(service.CallRecord{
			UserKey: userKey, Scene: service.SceneChat, Model: quota.Model,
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
			UserKey: userKey, Scene: service.SceneChat, Model: quota.Model,
			Status: service.CallStatusError, ErrorMsg: msg,
			LatencyMs: time.Since(start).Milliseconds(), Degraded: quota.Degraded,
		})
	}

	// 只携带最近若干条历史，降低 token 消耗
	msgs := truncateHistory(req.Messages, ai.HistoryLimit)

	dsReq := deepSeekRequest{
		Model:     quota.Model,
		Messages:  msgs,
		Stream:    req.Stream,
		MaxTokens: quota.MaxTokens,
	}
	if req.Stream {
		dsReq.StreamOptions = &streamOptions{IncludeUsage: true}
	}

	// 显式传 thinking 参数，避免模型默认行为；降级时强制关闭思考（推理 token 同样计费）
	if req.DeepThinking && !quota.Degraded {
		dsReq.Thinking = &thinkingCfg{Type: "enabled"}
	} else {
		dsReq.Thinking = &thinkingCfg{Type: "disabled"}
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

	// 读取响应并捕获 token 用量与首字延迟
	var promptTokens, completionTokens, ttftMs int64
	if req.Stream {
		promptTokens, completionTokens, ttftMs, _ = handleStreamResponse(c, resp.Body)
	} else {
		promptTokens, completionTokens, _ = handleNonStreamResponse(c, resp.Body)
	}

	// 记录用量与预估成本，用于每日预算控制
	if promptTokens+completionTokens > 0 {
		service.RecordUsage(service.IdentityKey(c), promptTokens, completionTokens, priceIn, priceOut)
	}

	// 看板埋点：成功调用
	service.LogAICall(service.CallRecord{
		UserKey: userKey, Scene: service.SceneChat, Model: quota.Model,
		PromptTokens: promptTokens, CompletionTokens: completionTokens,
		PriceIn: priceIn, PriceOut: priceOut,
		LatencyMs: time.Since(start).Milliseconds(), TTFTMs: ttftMs,
		Status: service.CallStatusOK, Degraded: quota.Degraded,
	})
}

// handleNonStreamResponse 非流式：读取完整 JSON 响应，转为前端兼容格式。
// 返回 token 用量与完整正文（正文用于多模态回复缓存）。
func handleNonStreamResponse(c *gin.Context, body io.Reader) (int64, int64, string) {
	respBody, err := io.ReadAll(body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read response"})
		return 0, 0, ""
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content          string `json:"content"`
				ReasoningContent string `json:"reasoning_content"`
			} `json:"message"`
		} `json:"choices"`
		Usage usageInfo `json:"usage"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse response"})
		return 0, 0, ""
	}

	var content, reasoning string
	if len(result.Choices) > 0 {
		content = result.Choices[0].Message.Content
		reasoning = result.Choices[0].Message.ReasoningContent
	}

	c.JSON(http.StatusOK, gin.H{
		"choices": []gin.H{
			{"message": gin.H{
				"content":           content,
				"reasoning_content": reasoning,
			}},
		},
	})

	return result.Usage.PromptTokens, result.Usage.CompletionTokens, content
}

// handleStreamResponse 流式：将 DeepSeek 的 SSE 流实时转发给前端，并返回 token 用量、首字延迟与完整正文。
// 完整正文用于多模态回复缓存（缓存命中时可整段回放）。
func handleStreamResponse(c *gin.Context, body io.Reader) (int64, int64, int64, string) {

	c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	c.Writer.WriteHeader(http.StatusOK)

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Streaming not supported"})
		return 0, 0, 0, ""
	}

	encoder := json.NewEncoder(c.Writer)
	reader := bufio.NewReader(body)

	streamStart := time.Now()
	var promptTokens, completionTokens, firstTokenMs int64
	var content strings.Builder

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err != io.EOF {
				log.Printf("Read error: %v", err)
				encoder.Encode(streamChunk{Err: "Stream read error"})
				flusher.Flush()
			}
			break
		}

		line = strings.TrimSpace(line)
		if line == "" || !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			encoder.Encode(streamChunk{Done: true})
			flusher.Flush()
			return promptTokens, completionTokens, firstTokenMs, content.String()
		}

		var chunk deepSeekStreamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}

		// 捕获用量（include_usage 时最后一块携带）
		if chunk.Usage != nil {
			promptTokens = chunk.Usage.PromptTokens
			completionTokens = chunk.Usage.CompletionTokens
		}

		for _, choice := range chunk.Choices {
			// 首个增量内容到达即视为首字（TTFT），更贴近用户体感
			if firstTokenMs == 0 && (choice.Delta.Content != "" || choice.Delta.ReasoningContent != "") {
				firstTokenMs = time.Since(streamStart).Milliseconds()
			}
			if choice.Delta.ReasoningContent != "" {
				encoder.Encode(streamChunk{R: choice.Delta.ReasoningContent})
				flusher.Flush()
			}
			if choice.Delta.Content != "" {
				content.WriteString(choice.Delta.Content)
				encoder.Encode(streamChunk{C: choice.Delta.Content})
				flusher.Flush()
			}
		}
	}

	encoder.Encode(streamChunk{Done: true})
	flusher.Flush()
	return promptTokens, completionTokens, firstTokenMs, content.String()
}

// truncateHistory 仅保留最近 limit 条消息，控制上下文长度以节省 token
func truncateHistory(msgs []ChatMessage, limit int) []ChatMessage {
	if limit <= 0 || len(msgs) <= limit {
		return msgs
	}
	return msgs[len(msgs)-limit:]
}

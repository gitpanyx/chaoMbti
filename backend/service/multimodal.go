// Package service 多模态识别适配层（冒烟阶段：OCR / ASR）
// 约定：OCR 与 ASR 默认复用 DeepSeek（无需额外 Key）；未配置 Key 时降级为 Mock，
// 保证链路零配置即可跑通。
package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"

	"mini-app-backend/config"
)

// OCRText 对图片做文字识别。
// 默认复用 DeepSeek（deepseek-flash 支持图片输入）：未配置 AI_VISION_* 时
// 回退到 AI_BASE_URL + DEEPSEEK_API_KEY；两者都没有才走 Mock。
// 返回：识别文本、供应商标识（mock / openai-compat）、错误
func OCRText(imageURL string) (string, string, error) {
	cfg := config.Load()

	baseURL := cfg.AI.VisionBaseURL
	if baseURL == "" {
		baseURL = cfg.AI.BaseURL
	}
	apiKey := cfg.AI.VisionAPIKey
	if apiKey == "" {
		apiKey = os.Getenv("DEEPSEEK_API_KEY")
	}
	model := cfg.AI.VisionModel
	if model == "" {
		model = "deepseek-flash"
	}

	if apiKey == "" || baseURL == "" {
		return "（Mock OCR）已识别到图片内容。当前未配置视觉模型（AI_VISION_API_KEY / AI_VISION_BASE_URL 或 DEEPSEEK_API_KEY），这是占位结果，配置后即可接入真实 OCR。", "mock", nil
	}

	reqBody := visionChatRequest{
		Model: model,
		Messages: []visionMessage{{
			Role: "user",
			Content: []visionPart{
				{Type: "text", Text: "请提取这张图片中的全部文字，按原有顺序输出，不要添加任何解释。"},
				{Type: "image_url", ImageURL: &visionImg{URL: imageURL}},
			},
		}},
		// deepseek-flash 是推理模型：会先输出 reasoning_content（思维链）再输出正文。
		// 该上限同时覆盖思维链，设太小会因思维链耗尽额度导致正文为空（finish_reason=length）。
		MaxTokens: 8192,
	}
	raw, err := json.Marshal(reqBody)
	if err != nil {
		return "", "", err
	}

	req, err := http.NewRequest("POST", baseURL, bytes.NewReader(raw))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)

	var out visionChatResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return "", "", fmt.Errorf("解析视觉模型响应失败：%s", truncate(string(data), 300))
	}
	if out.Error != nil && out.Error.Message != "" {
		return "", "", fmt.Errorf(out.Error.Message)
	}
	if len(out.Choices) == 0 {
		return "", "", fmt.Errorf("视觉模型无返回内容")
	}
	content := strings.TrimSpace(out.Choices[0].Message.Content)
	if content == "" {
		// 推理模型思维链耗尽 token 时会返回空正文，记录以便排查
		log.Printf("[OCR] 模型返回空内容 finish_reason=%q reasoning_len=%d",
			out.Choices[0].FinishReason, len(out.Choices[0].Message.ReasoningContent))
	}
	return content, "openai-compat", nil
}

// ASRText 对音频做语音转文字。
// 默认复用 DeepSeek 的 /v1/tools/asr（multipart 字段 file，仅接受 16-bit PCM WAV / Ogg Opus）：
// 未配置 AI_ASR_* 时回退到 https://api.deepseek.com/v1/tools/asr + DEEPSEEK_API_KEY；
// 若显式配置了 AI_ASR_BASE_URL 则按 OpenAI /audio/transcriptions 兼容协议调用。
// 返回：识别文本、供应商标识（mock / deepseek / openai-compat）、错误
func ASRText(audioPath, filename string) (string, string, error) {
	cfg := config.Load()

	baseURL := cfg.AI.ASRBaseURL
	if baseURL == "" {
		baseURL = "https://api.deepseek.com/v1/tools/asr"
	}
	apiKey := cfg.AI.ASRAPIKey
	if apiKey == "" {
		apiKey = os.Getenv("DEEPSEEK_API_KEY")
	}
	if apiKey == "" {
		return "（Mock ASR）已收到语音。当前未配置语音模型（AI_ASR_API_KEY 或 DEEPSEEK_API_KEY），这是占位转写结果，配置后即可接入真实 ASR。", "mock", nil
	}

	// DeepSeek 的 tools/asr 走 multipart 且不接收 model 字段；OpenAI 兼容接口需要 model
	isDeepSeek := strings.Contains(baseURL, "/tools/asr")

	f, err := os.Open(audioPath)
	if err != nil {
		return "", "", err
	}
	defer f.Close()

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", filename)
	if err != nil {
		return "", "", err
	}
	if _, err := io.Copy(fw, f); err != nil {
		return "", "", err
	}
	if !isDeepSeek && cfg.AI.ASRModel != "" {
		_ = w.WriteField("model", cfg.AI.ASRModel)
	}
	if err := w.Close(); err != nil {
		return "", "", err
	}

	req, err := http.NewRequest("POST", baseURL, &buf)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := (&http.Client{Timeout: 120 * time.Second}).Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)

	var out struct {
		Text  string `json:"text"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", "", fmt.Errorf("解析语音模型响应失败：%s", truncate(string(data), 300))
	}
	if out.Error != nil && out.Error.Message != "" {
		return "", "", fmt.Errorf(out.Error.Message)
	}
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("语音转写失败（HTTP %d）：%s", resp.StatusCode, truncate(string(data), 300))
	}
	provider := "openai-compat"
	if isDeepSeek {
		provider = "deepseek"
	}
	return strings.TrimSpace(out.Text), provider, nil
}

// ---------- OpenAI 兼容「视觉对话」请求/响应结构 ----------

type visionChatRequest struct {
	Model     string          `json:"model"`
	Messages  []visionMessage `json:"messages"`
	MaxTokens int             `json:"max_tokens"`
}

type visionMessage struct {
	Role    string       `json:"role"`
	Content []visionPart `json:"content"`
}

type visionPart struct {
	Type     string     `json:"type"`
	Text     string     `json:"text,omitempty"`
	ImageURL *visionImg `json:"image_url,omitempty"`
}

type visionImg struct {
	URL string `json:"url"`
}

type visionChatResponse struct {
	Choices []struct {
		Message struct {
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// truncate 截断过长文本，避免错误信息把响应塞爆
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

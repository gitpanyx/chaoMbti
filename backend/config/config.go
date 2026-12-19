// Package config 提供应用配置加载功能，支持从环境变量读取并带有默认值
package config

import (
	"os"
	"strconv"
)

// Config 应用的全局配置聚合体
type Config struct {
	AppEnv   string // 运行环境：development / production（由 APP_ENV 决定）
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	AI       AIConfig
	SMS      SMSConfig
}

// SMSConfig 短信验证码服务配置
type SMSConfig struct {
	Provider           string // 服务商：mock（默认）/ 其它待接入
	CodeTTLSeconds     int    // 验证码有效期（秒）
	CooldownSeconds    int    // 同一手机号重发间隔（秒）
	DailyLimitPerPhone int    // 同一手机号每日发送上限
}

// ServerConfig HTTP 服务器配置
type ServerConfig struct {
	Port string // 监听端口，如 ":8080"
	Mode string // Gin 运行模式：debug / release / test
}

// DatabaseConfig MySQL 数据库连接配置
type DatabaseConfig struct {
	Host     string // 数据库主机地址
	Port     string // 数据库端口
	User     string // 数据库用户名
	Password string // 数据库密码
	DBName   string // 数据库名称
}

// JWTConfig JWT 鉴权配置
type JWTConfig struct {
	Secret string // JWT 签名密钥
}

// AIConfig 大模型（DeepSeek）调用与成本控制配置
type AIConfig struct {
	BaseURL                string  // DeepSeek Chat Completions 接口地址
	Model                  string  // 默认模型
	DegradeModel           string  // 降级时使用的更便宜模型（为空则不换模型）
	MaxTokensChatInt       int     // 通用聊天输出 token 上限
	MaxTokensPersonality   int     // 人格/茶铺场景输出 token 上限
	DegradedMaxTokens      int     // 降级后的输出 token 上限
	HistoryLimit           int     // 携带的历史消息条数上限（省 token）
	DailyBudgetYuan        float64 // 每用户每日预算（元），超过则限流
	DegradeRatio           float64 // 达到预算的该比例后开始降级（如 0.8）
	PriceInputPerM         float64 // 默认模型输入单价（元/百万 token）
	PriceOutputPerM        float64 // 默认模型输出单价（元/百万 token）
	DegradePriceInputPerM  float64 // 降级模型输入单价（元/百万 token）
	DegradePriceOutputPerM float64 // 降级模型输出单价（元/百万 token）
	RateLimitPerMin        int     // 每身份每分钟最大请求数（限流防刷）

	// 多模态（冒烟阶段：OCR / ASR）
	// OCR 默认复用 DeepSeek（deepseek-flash 支持图片输入）；
	// ASR 默认复用 DeepSeek /v1/tools/asr（仅接受 16-bit PCM WAV / Ogg Opus）。
	VisionBaseURL string // 视觉模型 Chat Completions 地址（为空则回退 AI_BASE_URL）
	VisionModel   string // 视觉模型名
	VisionAPIKey  string // 视觉模型 Key（为空则回退 DEEPSEEK_API_KEY）
	ASRBaseURL    string // 语音转写地址（为空则回退 DeepSeek /v1/tools/asr；非空时按 OpenAI /audio/transcriptions 兼容协议）
	ASRModel      string // 语音模型名（仅 OpenAI 兼容接口需要，DeepSeek tools/asr 不使用）
	ASRAPIKey     string // 语音模型 Key（为空则回退 DEEPSEEK_API_KEY）

	// 评测（harness）相关
	EvalModel          string  // LLM 裁判使用的模型（默认更便宜的模型）
	EvalSampleRatio    float64 // 规则通过的用例中送裁判的抽样比例（0~1）
	EvalSampleMax      int     // 单批抽样送裁判的条数上限
	EvalJudgeBatch     int     // 每次裁判请求携带的用例条数（批量提问省 token）
	EvalJudgeMaxTokens int     // 裁判单次输出 token 上限
	EvalDailyCostLimit float64 // 评测跑批每日花费上限（元），达到后停止抽样跑批；<=0 表示不限制
}

// PriceFor 返回指定模型对应的（输入, 输出）单价（元/百万 token）
func (a AIConfig) PriceFor(model string) (float64, float64) {
	if a.DegradeModel != "" && model == a.DegradeModel {
		return a.DegradePriceInputPerM, a.DegradePriceOutputPerM
	}
	return a.PriceInputPerM, a.PriceOutputPerM
}

// Load 从环境变量加载配置，缺失项使用默认值填充
func Load() *Config {
	return &Config{
		AppEnv: getEnv("APP_ENV", "development"),
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", ":8080"),
			Mode: getEnv("GIN_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "127.0.0.1"),
			Port:     getEnv("DB_PORT", "3306"),
			User:     getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", ""),
			DBName:   getEnv("DB_NAME", "mini_app"),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "mini-app-secret-key"),
		},
		AI: AIConfig{
			BaseURL:                getEnv("AI_BASE_URL", "https://api.deepseek.com/v1/chat/completions"),
			Model:                  getEnv("AI_MODEL", "deepseek-v4-pro"),
			DegradeModel:           getEnv("AI_DEGRADE_MODEL", "deepseek-flash"),
			MaxTokensChatInt:       getEnvInt("AI_MAX_TOKENS_CHAT", 800),
			MaxTokensPersonality:   getEnvInt("AI_MAX_TOKENS_PERSONALITY", 600),
			DegradedMaxTokens:      getEnvInt("AI_DEGRADED_MAX_TOKENS", 256),
			HistoryLimit:           getEnvInt("AI_HISTORY_LIMIT", 8),
			DailyBudgetYuan:        getEnvFloat("AI_DAILY_BUDGET_YUAN", 1.0),
			DegradeRatio:           getEnvFloat("AI_DEGRADE_RATIO", 0.8),
			PriceInputPerM:         getEnvFloat("AI_PRICE_INPUT_PER_M", 9.5),
			PriceOutputPerM:        getEnvFloat("AI_PRICE_OUTPUT_PER_M", 28.5),
			DegradePriceInputPerM:  getEnvFloat("AI_DEGRADE_PRICE_INPUT_PER_M", 2.2),
			DegradePriceOutputPerM: getEnvFloat("AI_DEGRADE_PRICE_OUTPUT_PER_M", 8.6),
			RateLimitPerMin:        getEnvInt("AI_RATE_LIMIT_PER_MIN", 10),

			// 多模态（冒烟阶段）：
			// OCR 默认复用 DeepSeek（deepseek-flash 支持图片输入）：未单独配置时回退到 AI_BASE_URL + DEEPSEEK_API_KEY
			// ASR 无 DeepSeek 接口，需单独配置 AI_ASR_*，否则走 Mock
			VisionBaseURL: getEnv("AI_VISION_BASE_URL", ""), // 空 → 回退 AI_BASE_URL
			VisionModel:   getEnv("AI_VISION_MODEL", "deepseek-flash"),
			VisionAPIKey:  getEnv("AI_VISION_API_KEY", ""), // 空 → 回退 DEEPSEEK_API_KEY
			ASRBaseURL:    getEnv("AI_ASR_BASE_URL", ""),
			ASRModel:      getEnv("AI_ASR_MODEL", "whisper-1"),
			ASRAPIKey:     getEnv("AI_ASR_API_KEY", ""),

			// 评测（harness）：裁判默认用更便宜的 flash 模型，抽样省 token
			EvalModel:          getEnv("EVAL_MODEL", "deepseek-flash"),
			EvalSampleRatio:    getEnvFloat("EVAL_SAMPLE_RATIO", 0.1),
			EvalSampleMax:      getEnvInt("EVAL_SAMPLE_MAX", 30),
			EvalJudgeBatch:     getEnvInt("EVAL_JUDGE_BATCH", 5),
			EvalJudgeMaxTokens: getEnvInt("EVAL_JUDGE_MAX_TOKENS", 1024),
			EvalDailyCostLimit: getEnvFloat("EVAL_DAILY_COST_LIMIT", 0.5),
		},
		SMS: SMSConfig{
			Provider:           getEnv("SMS_PROVIDER", "mock"),
			CodeTTLSeconds:     getEnvInt("SMS_CODE_TTL_SECONDS", 300),
			CooldownSeconds:    getEnvInt("SMS_COOLDOWN_SECONDS", 60),
			DailyLimitPerPhone: getEnvInt("SMS_DAILY_LIMIT_PER_PHONE", 10),
		},
	}
}

// DSN 构建 MySQL 连接字符串（DSN 格式）
func (d *DatabaseConfig) DSN() string {
	return d.User + ":" + d.Password + "@tcp(" + d.Host + ":" + d.Port + ")/" +
		d.DBName + "?charset=utf8mb4&parseTime=True&loc=Local"
}

// getEnv 读取环境变量，不存在时返回默认值
func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

// getEnvInt 读取整型环境变量，解析失败时返回默认值
func getEnvInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if n, err := strconv.Atoi(val); err == nil {
			return n
		}
	}
	return defaultVal
}

// getEnvFloat 读取浮点型环境变量，解析失败时返回默认值
func getEnvFloat(key string, defaultVal float64) float64 {
	if val := os.Getenv(key); val != "" {
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
	}
	return defaultVal
}

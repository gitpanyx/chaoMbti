// Package service 提供跨控制器的业务服务，如 AI 用量配额与成本控制
package service

import (
	"fmt"
	"sync"
	"time"

	"mini-app-backend/config"
	"mini-app-backend/database"
	"mini-app-backend/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// manualDegrade 用户手动开启的“省流模式”开关（按身份键存储，重启后清空）
var (
	manualMu      sync.RWMutex
	manualDegrade = map[string]bool{}
)

// SetManualDegrade 设置某身份是否手动降级（省流模式）
func SetManualDegrade(userKey string, on bool) {
	manualMu.Lock()
	defer manualMu.Unlock()
	if on {
		manualDegrade[userKey] = true
	} else {
		delete(manualDegrade, userKey)
	}
}

// IsManualDegrade 查询某身份是否手动开启了降级
func IsManualDegrade(userKey string) bool {
	manualMu.RLock()
	defer manualMu.RUnlock()
	return manualDegrade[userKey]
}

// defaultQuotaPolicy 以 config.AI（环境变量默认值）构造初始策略
func defaultQuotaPolicy() model.QuotaPolicy {
	ai := config.Load().AI
	return model.QuotaPolicy{
		ID:                1,
		DailyBudgetYuan:   ai.DailyBudgetYuan,
		DegradeRatio:      ai.DegradeRatio,
		DegradedMaxTokens: ai.DegradedMaxTokens,
		DegradeModel:      ai.DegradeModel,
		RateLimitPerMin:   ai.RateLimitPerMin,
	}
}

// GetQuotaPolicy 读取全局额度策略（单行记录）；数据库未就绪或表为空时以 config 默认值兜底
func GetQuotaPolicy() model.QuotaPolicy {
	def := defaultQuotaPolicy()
	if database.DB == nil {
		return def
	}
	var p model.QuotaPolicy
	if err := database.DB.First(&p, 1).Error; err == nil {
		return p
	}
	// 首次访问：落库初始化默认策略
	database.DB.Create(&def)
	return def
}

// SaveQuotaPolicy 保存全局额度策略（单行 upsert）
func SaveQuotaPolicy(p model.QuotaPolicy) error {
	p.ID = 1
	return database.DB.Save(&p).Error
}

// dateLayout 用量按天聚合使用的日期格式
const dateLayout = "2006-01-02"

// TodayDate 返回今天的日期字符串（本地时区）
func TodayDate() string {
	return time.Now().Format(dateLayout)
}

// IdentityKey 生成配额主体键：已登录用 "u:<id>"，未登录按 IP "ip:<ip>"
func IdentityKey(c *gin.Context) string {
	if v, ok := c.Get("user_id"); ok {
		if id, ok := v.(uint); ok && id > 0 {
			return fmt.Sprintf("u:%d", id)
		}
	}
	return "ip:" + c.ClientIP()
}

// GetTodayUsage 查询某身份今日的用量记录，不存在时返回零值
func GetTodayUsage(userKey string) model.TokenUsage {
	var u model.TokenUsage
	database.DB.Where("user_key = ? AND date = ?", userKey, TodayDate()).First(&u)
	return u
}

// RecordUsage 累加某身份今日的 token 用量与预估成本（原子 upsert）
func RecordUsage(userKey string, prompt, completion int64, priceIn, priceOut float64) {
	cost := float64(prompt)/1e6*priceIn + float64(completion)/1e6*priceOut
	database.DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_key"}, {Name: "date"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"prompt_tokens":     gorm.Expr("prompt_tokens + ?", prompt),
			"completion_tokens": gorm.Expr("completion_tokens + ?", completion),
			"total_tokens":      gorm.Expr("total_tokens + ?", prompt+completion),
			"cost_yuan":         gorm.Expr("cost_yuan + ?", cost),
			"requests":          gorm.Expr("requests + ?", 1),
			"updated_at":        time.Now(),
		}),
	}).Create(&model.TokenUsage{
		UserKey:          userKey,
		Date:             TodayDate(),
		PromptTokens:     prompt,
		CompletionTokens: completion,
		TotalTokens:      prompt + completion,
		CostYuan:         cost,
		Requests:         1,
	})
}

// QuotaState 一次请求的配额判定结果
type QuotaState struct {
	Allowed   bool    // 是否放行
	Degraded  bool    // 是否已进入降级档
	Used      float64 // 今日已用（元）
	Budget    float64 // 每日预算（元）
	Model     string  // 实际使用的模型
	MaxTokens int     // 实际使用的输出上限
}

// CheckQuota 依据今日已用成本判定：未超预算放行；超过降级比例则降级；超过预算则限流。
// 预算 / 降级阈值 / 降级模型 / 输出上限均取自可配置的额度策略（管理后台在线调整）。
func CheckQuota(c *gin.Context, cfg *config.Config, baseModel string, baseMaxTokens int) QuotaState {
	policy := GetQuotaPolicy()
	key := IdentityKey(c)
	used := GetTodayUsage(key).CostYuan

	st := QuotaState{
		Used:      used,
		Budget:    policy.DailyBudgetYuan,
		Model:     baseModel,
		MaxTokens: baseMaxTokens,
	}

	// 预算 <= 0 视为不限制
	if policy.DailyBudgetYuan > 0 && used >= policy.DailyBudgetYuan {
		st.Allowed = false
		return st
	}

	// 达到降级阈值，或用户手动开启省流模式：换更便宜模型 + 缩短输出
	if (policy.DailyBudgetYuan > 0 && used >= policy.DailyBudgetYuan*policy.DegradeRatio) || IsManualDegrade(key) {
		st.Degraded = true
		if policy.DegradedMaxTokens > 0 {
			st.MaxTokens = policy.DegradedMaxTokens
		}
		if policy.DegradeModel != "" {
			st.Model = policy.DegradeModel
		}
	}

	st.Allowed = true
	return st
}

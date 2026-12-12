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

// CheckQuota 依据今日已用成本判定：未超预算放行；超过降级比例则降级；超过预算则限流
func CheckQuota(c *gin.Context, cfg *config.Config, baseModel string, baseMaxTokens int) QuotaState {
	ai := cfg.AI
	key := IdentityKey(c)
	used := GetTodayUsage(key).CostYuan

	st := QuotaState{
		Used:      used,
		Budget:    ai.DailyBudgetYuan,
		Model:     baseModel,
		MaxTokens: baseMaxTokens,
	}

	// 超过每日预算：直接限流
	if used >= ai.DailyBudgetYuan {
		st.Allowed = false
		return st
	}

	// 达到降级阈值，或用户手动开启省流模式：换更便宜模型 + 缩短输出
	if used >= ai.DailyBudgetYuan*ai.DegradeRatio || IsManualDegrade(key) {
		st.Degraded = true
		st.MaxTokens = ai.DegradedMaxTokens
		if ai.DegradeModel != "" {
			st.Model = ai.DegradeModel
		}
	}

	st.Allowed = true
	return st
}

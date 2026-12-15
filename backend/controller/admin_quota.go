// Package controller 管理后台：AI 额度策略
package controller

import (
	"net/http"
	"strings"

	"mini-app-backend/config"
	"mini-app-backend/database"
	"mini-app-backend/model"
	"mini-app-backend/service"

	"github.com/gin-gonic/gin"
)

// GetAdminQuotaPolicy 返回当前额度策略，并附带模型单价参考供前端提示
func GetAdminQuotaPolicy(c *gin.Context) {
	ai := config.Load().AI
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"policy": service.GetQuotaPolicy(),
		"pricing": gin.H{
			"model":                      ai.Model,
			"price_input_per_m":          ai.PriceInputPerM,
			"price_output_per_m":         ai.PriceOutputPerM,
			"degrade_price_input_per_m":  ai.DegradePriceInputPerM,
			"degrade_price_output_per_m": ai.DegradePriceOutputPerM,
		},
	}})
}

// UpdateAdminQuotaPolicy 更新额度策略，写库后立即对后续请求生效
func UpdateAdminQuotaPolicy(c *gin.Context) {
	var req struct {
		DailyBudgetYuan   *float64 `json:"daily_budget_yuan"`
		DegradeRatio      *float64 `json:"degrade_ratio"`
		DegradedMaxTokens *int     `json:"degraded_max_tokens"`
		DegradeModel      *string  `json:"degrade_model"`
		RateLimitPerMin   *int     `json:"rate_limit_per_min"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}

	p := service.GetQuotaPolicy()
	if req.DailyBudgetYuan != nil {
		if *req.DailyBudgetYuan < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "每日预算不能为负"})
			return
		}
		p.DailyBudgetYuan = *req.DailyBudgetYuan
	}
	if req.DegradeRatio != nil {
		if *req.DegradeRatio < 0 || *req.DegradeRatio > 1 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "降级比例需在 0~1 之间"})
			return
		}
		p.DegradeRatio = *req.DegradeRatio
	}
	if req.DegradedMaxTokens != nil {
		if *req.DegradedMaxTokens < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "降级输出上限不能为负"})
			return
		}
		p.DegradedMaxTokens = *req.DegradedMaxTokens
	}
	if req.DegradeModel != nil {
		p.DegradeModel = strings.TrimSpace(*req.DegradeModel)
	}
	if req.RateLimitPerMin != nil {
		if *req.RateLimitPerMin < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "每分钟请求上限不能为负"})
			return
		}
		p.RateLimitPerMin = *req.RateLimitPerMin
	}

	if err := service.SaveQuotaPolicy(p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "保存失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": p})
}

// AdminQuotaOverview 今日额度使用概览：总花费 / 请求数 / 活跃身份 与消耗 Top 身份
func AdminQuotaOverview(c *gin.Context) {
	policy := service.GetQuotaPolicy()
	today := service.TodayDate()

	var agg struct {
		Cost     float64 `json:"cost"`
		Requests int64   `json:"requests"`
		Tokens   int64   `json:"tokens"`
		Keys     int64   `json:"keys"`
	}
	database.DB.Model(&model.TokenUsage{}).Where("date = ?", today).
		Select("COALESCE(SUM(cost_yuan),0) AS cost, COALESCE(SUM(requests),0) AS requests, " +
			"COALESCE(SUM(total_tokens),0) AS tokens, COUNT(*) AS `keys`").Scan(&agg)

	var rows []model.TokenUsage
	database.DB.Model(&model.TokenUsage{}).Where("date = ?", today).
		Order("cost_yuan DESC").Limit(20).Find(&rows)

	keys := make([]string, 0, len(rows))
	for _, r := range rows {
		keys = append(keys, r.UserKey)
	}
	names := fillNames(keys)

	list := make([]recordItem, 0, len(rows))
	for _, r := range rows {
		name, isUser := displayName(r.UserKey, names)
		list = append(list, recordItem{TokenUsage: r, Name: name, IsUser: isUser})
	}

	usedRatio := 0.0
	if policy.DailyBudgetYuan > 0 {
		usedRatio = agg.Cost / policy.DailyBudgetYuan
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"today":             today,
		"usage":             gin.H{"cost_yuan": agg.Cost, "requests": agg.Requests, "tokens": agg.Tokens, "identities": agg.Keys},
		"budget_used_ratio": usedRatio,
		"top":               list,
	}})
}

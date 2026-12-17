// Package controller 管理后台：AI 观板（成本 / 性能）指标接口
package controller

import (
	"math"
	"net/http"
	"time"

	"mini-app-backend/database"
	"mini-app-backend/model"
	"mini-app-backend/service"

	"github.com/gin-gonic/gin"
)

// metricsStart 统计起始时间：近 days 天（含今天），从当天零点起算
func metricsStart(c *gin.Context) time.Time {
	days := queryInt(c, "days", 7, 90)
	now := time.Now()
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return midnight.AddDate(0, 0, -(days - 1))
}

// AdminMetricsOverview 概览指标：调用量、成功率、token、成本、平均耗时与首字延迟
func AdminMetricsOverview(c *gin.Context) {
	start := metricsStart(c)

	type statusRow struct {
		Status string `json:"status"`
		Cnt    int64  `json:"cnt"`
	}
	var statusRows []statusRow
	database.DB.Model(&model.AICallLog{}).
		Where("created_at >= ?", start).
		Select("status, COUNT(*) AS cnt").Group("status").Scan(&statusRows)

	var totalCalls, okCalls, errorCalls, rateLimited int64
	for _, r := range statusRows {
		totalCalls += r.Cnt
		switch r.Status {
		case "ok":
			okCalls = r.Cnt
		case "error":
			errorCalls = r.Cnt
		case "rate_limited":
			rateLimited = r.Cnt
		}
	}

	var agg struct {
		PromptTokens     int64   `json:"prompt_tokens"`
		CompletionTokens int64   `json:"completion_tokens"`
		Cost             float64 `json:"cost"`
		AvgLatency       float64 `json:"avg_latency"`
		AvgTTFT          float64 `json:"avg_ttft"`
	}
	database.DB.Model(&model.AICallLog{}).
		Where("created_at >= ?", start).
		Select("COALESCE(SUM(prompt_tokens),0) AS prompt_tokens, " +
			"COALESCE(SUM(completion_tokens),0) AS completion_tokens, " +
			"COALESCE(SUM(cost_yuan),0) AS cost, " +
			"COALESCE(AVG(latency_ms),0) AS avg_latency, " +
			"COALESCE(AVG(CASE WHEN ttft_ms > 0 THEN ttft_ms END),0) AS avg_ttft").
		Scan(&agg)

	// p95 端到端耗时：按耗时升序取第 95 百分位
	var p95 float64
	if totalCalls > 0 {
		offset := int(math.Floor(float64(totalCalls) * 0.95))
		if offset >= int(totalCalls) {
			offset = int(totalCalls) - 1
		}
		var row model.AICallLog
		database.DB.Model(&model.AICallLog{}).
			Where("created_at >= ?", start).
			Order("latency_ms ASC").Offset(offset).Limit(1).Find(&row)
		p95 = float64(row.LatencyMs)
	}

	successRate := 0.0
	if totalCalls > 0 {
		successRate = math.Round(float64(okCalls)/float64(totalCalls)*10000) / 100
	}

	// 缓存命中次数：命中缓存的调用不消耗 token（tokens / 成本均为 0），单列以便区分「消耗 token」与「走缓存」
	var cachedCalls int64
	database.DB.Model(&model.AICallLog{}).
		Where("created_at >= ? AND cached = ?", start, true).
		Count(&cachedCalls)

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"total_calls":       totalCalls,
		"ok_calls":          okCalls,
		"error_calls":       errorCalls,
		"rate_limited":      rateLimited,
		"cached_calls":      cachedCalls,
		"token_calls":       totalCalls - cachedCalls,
		"success_rate":      successRate,
		"prompt_tokens":     agg.PromptTokens,
		"completion_tokens": agg.CompletionTokens,
		"total_tokens":      agg.PromptTokens + agg.CompletionTokens,
		"cost_yuan":         agg.Cost,
		"avg_latency_ms":    math.Round(agg.AvgLatency),
		"avg_ttft_ms":       math.Round(agg.AvgTTFT),
		"p95_latency_ms":    p95,
	}})
}

// metricsTrendRow 每日趋势行
type metricsTrendRow struct {
	Date             string  `json:"date"`
	Calls            int64   `json:"calls"`
	Errors           int64   `json:"errors"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CompletionTokens int64   `json:"completion_tokens"`
	CostYuan         float64 `json:"cost_yuan"`
	AvgLatencyMs     float64 `json:"avg_latency_ms"`
	AvgTTFTMs        float64 `json:"avg_ttft_ms"`
}

// AdminMetricsTrend 每日调用量 / 成本 / 错误 / 耗时趋势
func AdminMetricsTrend(c *gin.Context) {
	start := metricsStart(c)

	var rows []metricsTrendRow
	database.DB.Model(&model.AICallLog{}).
		Where("created_at >= ?", start).
		Select("DATE_FORMAT(created_at, '%Y-%m-%d') AS date, " +
			"COUNT(*) AS calls, " +
			"SUM(CASE WHEN status = 'error' THEN 1 ELSE 0 END) AS errors, " +
			"COALESCE(SUM(prompt_tokens),0) AS prompt_tokens, " +
			"COALESCE(SUM(completion_tokens),0) AS completion_tokens, " +
			"COALESCE(SUM(cost_yuan),0) AS cost_yuan, " +
			"COALESCE(AVG(latency_ms),0) AS avg_latency_ms, " +
			"COALESCE(AVG(CASE WHEN ttft_ms > 0 THEN ttft_ms END),0) AS avg_ttft_ms").
		Group("DATE_FORMAT(created_at, '%Y-%m-%d')").
		Order("date ASC").Scan(&rows)

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": rows})
}

// AdminMetricsLatency 耗时分布：端到端耗时分桶 + 首字延迟分桶
func AdminMetricsLatency(c *gin.Context) {
	start := metricsStart(c)

	var dist struct {
		Lt1   int64 `json:"lt1"`
		Mid1  int64 `json:"mid1"`
		Mid2  int64 `json:"mid2"`
		Mid3  int64 `json:"mid3"`
		Gt    int64 `json:"gt"`
		TtftA int64 `json:"ttft_a"`
		TtftB int64 `json:"ttft_b"`
		TtftC int64 `json:"ttft_c"`
		TtftD int64 `json:"ttft_d"`
	}
	database.DB.Model(&model.AICallLog{}).
		Where("created_at >= ?", start).
		Select("SUM(CASE WHEN latency_ms < 1000 THEN 1 ELSE 0 END) AS lt1, " +
			"SUM(CASE WHEN latency_ms >= 1000 AND latency_ms < 3000 THEN 1 ELSE 0 END) AS mid1, " +
			"SUM(CASE WHEN latency_ms >= 3000 AND latency_ms < 5000 THEN 1 ELSE 0 END) AS mid2, " +
			"SUM(CASE WHEN latency_ms >= 5000 AND latency_ms < 10000 THEN 1 ELSE 0 END) AS mid3, " +
			"SUM(CASE WHEN latency_ms >= 10000 THEN 1 ELSE 0 END) AS gt, " +
			"SUM(CASE WHEN ttft_ms > 0 AND ttft_ms < 500 THEN 1 ELSE 0 END) AS ttft_a, " +
			"SUM(CASE WHEN ttft_ms >= 500 AND ttft_ms < 1000 THEN 1 ELSE 0 END) AS ttft_b, " +
			"SUM(CASE WHEN ttft_ms >= 1000 AND ttft_ms < 2000 THEN 1 ELSE 0 END) AS ttft_c, " +
			"SUM(CASE WHEN ttft_ms >= 2000 THEN 1 ELSE 0 END) AS ttft_d").
		Scan(&dist)

	type bucket struct {
		Label string `json:"label"`
		Count int64  `json:"count"`
	}
	latency := []bucket{
		{Label: "<1s", Count: dist.Lt1},
		{Label: "1-3s", Count: dist.Mid1},
		{Label: "3-5s", Count: dist.Mid2},
		{Label: "5-10s", Count: dist.Mid3},
		{Label: "≥10s", Count: dist.Gt},
	}
	ttft := []bucket{
		{Label: "<0.5s", Count: dist.TtftA},
		{Label: "0.5-1s", Count: dist.TtftB},
		{Label: "1-2s", Count: dist.TtftC},
		{Label: "≥2s", Count: dist.TtftD},
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"latency": latency,
		"ttft":    ttft,
	}})
}

// sceneCostRow 按场景聚合的成本行
type sceneCostRow struct {
	Scene            string  `json:"scene"`
	Calls            int64   `json:"calls"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CompletionTokens int64   `json:"completion_tokens"`
	CostYuan         float64 `json:"cost_yuan"`
}

// AdminMetricsCostBreakdown 按场景拆分的调用量与成本
func AdminMetricsCostBreakdown(c *gin.Context) {
	start := metricsStart(c)

	var rows []sceneCostRow
	database.DB.Model(&model.AICallLog{}).
		Where("created_at >= ?", start).
		Select("scene, COUNT(*) AS calls, " +
			"COALESCE(SUM(prompt_tokens),0) AS prompt_tokens, " +
			"COALESCE(SUM(completion_tokens),0) AS completion_tokens, " +
			"COALESCE(SUM(cost_yuan),0) AS cost_yuan").
		Group("scene").Order("cost_yuan DESC").Scan(&rows)

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": rows})
}

// callItem 调用明细行 + 可读名称
type callItem struct {
	model.AICallLog
	Name   string `json:"name"`
	IsUser bool   `json:"is_user"`
}

// AdminMetricsCalls 最近调用明细，支持分页与场景 / 状态筛选
func AdminMetricsCalls(c *gin.Context) {
	page := queryInt(c, "page", 1, 0)
	size := queryInt(c, "size", 20, 100)
	start := metricsStart(c)

	q := database.DB.Model(&model.AICallLog{}).Where("created_at >= ?", start)
	if scene := c.Query("scene"); scene != "" {
		q = q.Where("scene = ?", scene)
	}
	if status := c.Query("status"); status != "" {
		q = q.Where("status = ?", status)
	}

	var total int64
	q.Count(&total)

	var rows []model.AICallLog
	q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows)

	keys := make([]string, 0, len(rows))
	for _, r := range rows {
		keys = append(keys, r.UserKey)
	}
	names := fillNames(keys)

	list := make([]callItem, 0, len(rows))
	for _, r := range rows {
		name, isUser := displayName(r.UserKey, names)
		list = append(list, callItem{AICallLog: r, Name: name, IsUser: isUser})
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"list": list, "total": total, "page": page, "size": size,
	}})
}

// AdminMetricsQuality 质量指标：最近跑批的正确率 / 幻觉率与抽样覆盖情况（供 AI 观板质量页）
func AdminMetricsQuality(c *gin.Context) {
	var latest model.EvalBatch
	hasLatest := database.DB.Where("status = ?", service.EvalStatusDone).Order("id DESC").First(&latest).Error == nil

	// 最近 20 次已完成批次，按时间升序（便于画趋势线）
	var list []model.EvalBatch
	database.DB.Where("status = ?", service.EvalStatusDone).Order("id DESC").Limit(20).Find(&list)
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}

	type trendRow struct {
		BatchID           uint    `json:"batch_id"`
		Date              string  `json:"date"`
		Accuracy          float64 `json:"accuracy"`
		HallucinationRate float64 `json:"hallucination_rate"`
		TotalCases        int     `json:"total_cases"`
		RulePassed        int     `json:"rule_passed"`
		JudgeSampled      int     `json:"judge_sampled"`
	}
	trend := make([]trendRow, 0, len(list))
	for _, b := range list {
		trend = append(trend, trendRow{
			BatchID: b.ID, Date: b.CreatedAt.Format("01-02 15:04"),
			Accuracy: b.Accuracy, HallucinationRate: b.HallucinationRate,
			TotalCases: b.TotalCases, RulePassed: b.RulePassed, JudgeSampled: b.JudgeSampled,
		})
	}

	resp := gin.H{
		"has_data": hasLatest,
		"trend":    trend,
		// 当日评测花费与上限（供前端展示，并在超限时提示已停止抽样跑批）
		"daily_spent":     service.EvalDailySpent(),
		"daily_limit":     service.EvalDailyCostLimit(),
		"budget_exceeded": service.EvalBudgetExceeded(),
	}
	if hasLatest {
		resp["latest"] = latest
		resp["rule_vs_judge"] = gin.H{
			"rule_passed":  latest.RulePassed,
			"rule_failed":  latest.TotalCases - latest.RulePassed,
			"judge_passed": latest.JudgePassed,
			"judge_failed": latest.JudgeSampled - latest.JudgePassed,
		}
		resp["coverage"] = gin.H{
			"total":   latest.TotalCases,
			"pool":    latest.RulePassed,
			"sampled": latest.JudgeSampled,
			"ratio":   latest.SampleRatio,
		}
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": resp})
}

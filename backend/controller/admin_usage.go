// Package controller 管理后台：AI 用量明细接口
package controller

import (
	"net/http"
	"strconv"
	"strings"

	"mini-app-backend/database"
	"mini-app-backend/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// usageAgg 按 user_key 聚合的用量行
type usageAgg struct {
	UserKey          string  `json:"user_key"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CompletionTokens int64   `json:"completion_tokens"`
	TotalTokens      int64   `json:"total_tokens"`
	CostYuan         float64 `json:"cost_yuan"`
	Requests         int64   `json:"requests"`
}

// usageItem 聚合结果 + 可读名称
type usageItem struct {
	usageAgg
	Name   string `json:"name"`
	IsUser bool   `json:"is_user"`
}

// recordItem 明细行 + 可读名称
type recordItem struct {
	model.TokenUsage
	Name   string `json:"name"`
	IsUser bool   `json:"is_user"`
}

// displayName 把身份键转成可读名称：u:1 → 用户昵称/手机号，ip:x → 游客
func displayName(key string, names map[string]string) (string, bool) {
	if strings.HasPrefix(key, "u:") {
		if n, ok := names[key]; ok && n != "" {
			return n, true
		}
		return "用户 " + strings.TrimPrefix(key, "u:"), true
	}
	return "游客 " + strings.TrimPrefix(key, "ip:"), false
}

// fillNames 批量把 u:<id> 解析为昵称 / 手机号
func fillNames(keys []string) map[string]string {
	ids := make([]uint, 0, len(keys))
	for _, k := range keys {
		if !strings.HasPrefix(k, "u:") {
			continue
		}
		if id, err := strconv.Atoi(strings.TrimPrefix(k, "u:")); err == nil {
			ids = append(ids, uint(id))
		}
	}

	names := map[string]string{}
	if len(ids) == 0 {
		return names
	}

	var users []model.User
	database.DB.Where("id IN ?", ids).Find(&users)
	for _, u := range users {
		name := u.Nickname
		if name == "" && u.Phone != nil {
			name = *u.Phone
		}
		names["u:"+strconv.Itoa(int(u.ID))] = name
	}
	return names
}

// applyDateRange 依据可选的 from/to（格式 2006-01-02）拼出 where 条件
func applyDateRange(q *gorm.DB, c *gin.Context) *gorm.DB {
	if from := c.Query("from"); from != "" {
		q = q.Where("date >= ?", from)
	}
	if to := c.Query("to"); to != "" {
		q = q.Where("date <= ?", to)
	}
	return q
}

// AdminUsageSummary 按用户汇总 AI 用量，花费倒排
func AdminUsageSummary(c *gin.Context) {
	q := applyDateRange(database.DB.Model(&model.TokenUsage{}), c)

	var rows []usageAgg
	q.Select("user_key, SUM(prompt_tokens) AS prompt_tokens, SUM(completion_tokens) AS completion_tokens, " +
		"SUM(total_tokens) AS total_tokens, SUM(cost_yuan) AS cost_yuan, SUM(requests) AS requests").
		Group("user_key").Order("cost_yuan DESC").Limit(200).Scan(&rows)

	keys := make([]string, 0, len(rows))
	for _, r := range rows {
		keys = append(keys, r.UserKey)
	}
	names := fillNames(keys)

	list := make([]usageItem, 0, len(rows))
	var totalTokens, totalRequests int64
	var totalCost float64
	for _, r := range rows {
		name, isUser := displayName(r.UserKey, names)
		list = append(list, usageItem{usageAgg: r, Name: name, IsUser: isUser})
		totalTokens += r.TotalTokens
		totalCost += r.CostYuan
		totalRequests += r.Requests
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"list": list,
		"totals": gin.H{
			"total_tokens": totalTokens,
			"cost_yuan":    totalCost,
			"requests":     totalRequests,
		},
	}})
}

// AdminUsageRecords 用量明细行（user_key × date），支持分页与筛选
func AdminUsageRecords(c *gin.Context) {
	page := queryInt(c, "page", 1, 0)
	size := queryInt(c, "size", 20, 100)

	q := applyDateRange(database.DB.Model(&model.TokenUsage{}), c)
	if uk := strings.TrimSpace(c.Query("user_key")); uk != "" {
		q = q.Where("user_key = ?", uk)
	}

	var total int64
	q.Count(&total)

	var rows []model.TokenUsage
	q.Order("date DESC, id DESC").Offset((page - 1) * size).Limit(size).Find(&rows)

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

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"list": list, "total": total, "page": page, "size": size,
	}})
}

// trendRow 每日用量趋势行
type trendRow struct {
	Date        string  `json:"date"`
	TotalTokens int64   `json:"total_tokens"`
	CostYuan    float64 `json:"cost_yuan"`
	Requests    int64   `json:"requests"`
}

// AdminUsageTrend 近 N 天每日 token 与花费趋势
func AdminUsageTrend(c *gin.Context) {
	days := queryInt(c, "days", 7, 90)

	var rows []trendRow
	database.DB.Model(&model.TokenUsage{}).
		Select("date, SUM(total_tokens) AS total_tokens, SUM(cost_yuan) AS cost_yuan, SUM(requests) AS requests").
		Group("date").Order("date DESC").Limit(days).Scan(&rows)

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": rows})
}

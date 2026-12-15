// Package controller 管理后台：概览量化统计
package controller

import (
	"net/http"
	"time"

	"mini-app-backend/database"
	"mini-app-backend/model"

	"github.com/gin-gonic/gin"
)

// AdminDashboard 汇总后台概览指标
func AdminDashboard(c *gin.Context) {
	var totalUsers, todayUsers int64
	database.DB.Model(&model.User{}).Count(&totalUsers)
	today := time.Now().Format("2006-01-02")
	database.DB.Model(&model.User{}).Where("DATE(created_at) = ?", today).Count(&todayUsers)

	var totalAssessments, totalRelations int64
	database.DB.Model(&model.Assessment{}).Count(&totalAssessments)
	database.DB.Model(&model.Relation{}).Count(&totalRelations)

	type agg struct {
		Tokens   int64   `json:"tokens"`
		Cost     float64 `json:"cost"`
		Requests int64   `json:"requests"`
	}
	var ai agg
	database.DB.Model(&model.TokenUsage{}).
		Select("COALESCE(SUM(total_tokens),0) AS tokens, COALESCE(SUM(cost_yuan),0) AS cost, COALESCE(SUM(requests),0) AS requests").
		Scan(&ai)

	// 近 7 天新增用户
	type dayRow struct {
		Date  string `json:"date"`
		Count int64  `json:"count"`
	}
	var growth []dayRow
	database.DB.Model(&model.User{}).
		Select("DATE_FORMAT(created_at, '%Y-%m-%d') AS date, COUNT(*) AS count").
		Where("created_at >= ?", time.Now().AddDate(0, 0, -6).Format("2006-01-02")).
		Group("DATE_FORMAT(created_at, '%Y-%m-%d')").Order("date ASC").Scan(&growth)

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"total_users":       totalUsers,
		"today_users":       todayUsers,
		"total_assessments": totalAssessments,
		"total_relations":   totalRelations,
		"ai": gin.H{
			"total_tokens": ai.Tokens,
			"cost_yuan":    ai.Cost,
			"requests":     ai.Requests,
		},
		"user_growth_7d": growth,
	}})
}

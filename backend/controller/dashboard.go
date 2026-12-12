// Package controller 仪表盘控制器，聚合首页所需的统计数据与活动日志
package controller

import (
	"net/http"

	"mini-app-backend/database"
	"mini-app-backend/model"

	"github.com/gin-gonic/gin"
)

// ActivityItem 前端活动列表项的 JSON 结构
type ActivityItem struct {
	Title string `json:"title"` // 活动标题
	Time  string `json:"time"`  // 活动时间（格式化后的字符串）
}

// GetDashboard 返回仪表盘全部数据：四维统计 + 用户总数 + 最近 5 条活动
func GetDashboard(c *gin.Context) {
	// 1. 读取仪表盘统计项，转为 map 方便取值
	var stats []model.DashboardStat
	database.DB.Find(&stats)

	statMap := make(map[string]string)
	for _, s := range stats {
		statMap[s.StatKey] = s.StatValue
	}

	// 2. 实时统计用户总数
	var totalUsers int64
	database.DB.Model(&model.User{}).Count(&totalUsers)

	// 3. 获取最近 5 条活动日志
	var activities []model.ActivityLog
	database.DB.Order("id desc").Limit(5).Find(&activities)

	// 4. 构造前端所需格式
	activityItems := make([]ActivityItem, 0, len(activities))
	for _, a := range activities {
		activityItems = append(activityItems, ActivityItem{
			Title: a.Title,
			Time:  a.CreatedAt.Format("01-02 15:04"),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "ok",
		"data": gin.H{
			"stats": gin.H{
				"today_visits": statMap["today_visits"],
				"total_users":  totalUsers,
				"total_orders": statMap["total_orders"],
				"revenue":      statMap["revenue"],
			},
			"activities": activityItems,
		},
	})
}

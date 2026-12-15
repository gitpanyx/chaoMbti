// Package controller AI 额度查询控制器
package controller

import (
	"net/http"

	"mini-app-backend/service"

	"github.com/gin-gonic/gin"
)

// GetQuota 返回当前身份今日的 AI 额度使用情况（已登录按用户、未登录按 IP）
func GetQuota(c *gin.Context) {
	policy := service.GetQuotaPolicy()

	key := service.IdentityKey(c)
	used := service.GetTodayUsage(key).CostYuan
	budget := policy.DailyBudgetYuan
	remaining := budget - used
	if remaining < 0 {
		remaining = 0
	}
	unlimited := budget <= 0
	degraded := !unlimited && used >= budget*policy.DegradeRatio
	blocked := !unlimited && used >= budget

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "ok",
		"data": gin.H{
			"used":      used,                         // 今日已用（元）
			"budget":    budget,                       // 每日预算（元）
			"remaining": remaining,                    // 今日剩余（元）
			"unlimited": unlimited,                    // 是否未设置预算（不限制）
			"degraded":  degraded,                     // 是否已进入降级档
			"blocked":   blocked,                      // 是否已用尽（限流中）
			"manual":    service.IsManualDegrade(key), // 是否手动开启了省流模式
		},
	})
}

// SetQuotaDegrade 手动开启/关闭省流（降级）模式
func SetQuotaDegrade(c *gin.Context) {
	var body struct {
		Degrade bool `json:"degrade"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "参数错误"})
		return
	}

	service.SetManualDegrade(service.IdentityKey(c), body.Degrade)
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "ok",
		"data": gin.H{"manual": body.Degrade},
	})
}

// Package controller 管理后台：AI 评测台（用例管理 + 跑批）
package controller

import (
	"net/http"
	"strings"

	"mini-app-backend/database"
	"mini-app-backend/model"
	"mini-app-backend/service"

	"github.com/gin-gonic/gin"
)

// evalCaseReq 评测用例写入请求
type evalCaseReq struct {
	Name           string `json:"name"`
	Scene          string `json:"scene"`
	Topic          string `json:"topic"`
	Label          string `json:"label"`
	Input          string `json:"input"`
	ExpectKeywords string `json:"expect_keywords"`
	ForbidKeywords string `json:"forbid_keywords"`
	MinLen         int    `json:"min_len"`
	MaxLen         int    `json:"max_len"`
	ExpectJSON     bool   `json:"expect_json"`
	RefAnswer      string `json:"ref_answer"`
	Enabled        *bool  `json:"enabled"`
	Sort           int    `json:"sort"`
}

// ListEvalCases 评测用例列表（支持按场景筛选）
func ListEvalCases(c *gin.Context) {
	q := database.DB.Model(&model.EvalCase{})
	if scene := c.Query("scene"); scene != "" {
		q = q.Where("scene = ?", scene)
	}
	var list []model.EvalCase
	q.Order("sort ASC, id ASC").Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": list})
}

// CreateEvalCase 新建评测用例
func CreateEvalCase(c *gin.Context) {
	var req evalCaseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Input = strings.TrimSpace(req.Input)
	if req.Name == "" || req.Input == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "用例名称与输入不能为空"})
		return
	}
	if req.Scene == "" {
		req.Scene = service.SceneChat
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	ec := model.EvalCase{
		Name: req.Name, Scene: req.Scene, Topic: req.Topic, Label: req.Label,
		Input: req.Input, ExpectKeywords: req.ExpectKeywords, ForbidKeywords: req.ForbidKeywords,
		MinLen: req.MinLen, MaxLen: req.MaxLen, ExpectJSON: req.ExpectJSON,
		RefAnswer: req.RefAnswer, Enabled: enabled, Sort: req.Sort,
	}
	if err := database.DB.Create(&ec).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "创建失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": ec})
}

// UpdateEvalCase 更新评测用例
func UpdateEvalCase(c *gin.Context) {
	var ec model.EvalCase
	if err := database.DB.First(&ec, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "用例不存在"})
		return
	}
	var req evalCaseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Input = strings.TrimSpace(req.Input)
	if req.Name == "" || req.Input == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "用例名称与输入不能为空"})
		return
	}
	if req.Scene == "" {
		req.Scene = service.SceneChat
	}

	ec.Name = req.Name
	ec.Scene = req.Scene
	ec.Topic = req.Topic
	ec.Label = req.Label
	ec.Input = req.Input
	ec.ExpectKeywords = req.ExpectKeywords
	ec.ForbidKeywords = req.ForbidKeywords
	ec.MinLen = req.MinLen
	ec.MaxLen = req.MaxLen
	ec.ExpectJSON = req.ExpectJSON
	ec.RefAnswer = req.RefAnswer
	ec.Sort = req.Sort
	if req.Enabled != nil {
		ec.Enabled = *req.Enabled
	}
	if err := database.DB.Save(&ec).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "保存失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": ec})
}

// DeleteEvalCase 删除评测用例
func DeleteEvalCase(c *gin.Context) {
	if err := database.DB.Delete(&model.EvalCase{}, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// RunEvalBatch 发起一次评测跑批（异步执行，立即返回批次 ID）
func RunEvalBatch(c *gin.Context) {
	var req struct {
		Note    string `json:"note"`
		CaseIDs []uint `json:"case_ids"`
	}
	_ = c.ShouldBindJSON(&req)

	id, err := service.StartEvalBatch(req.CaseIDs, req.Note)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"batch_id": id}})
}

// ListEvalBatches 跑批列表（分页，倒序）
func ListEvalBatches(c *gin.Context) {
	page := queryInt(c, "page", 1, 0)
	size := queryInt(c, "size", 20, 100)

	var total int64
	database.DB.Model(&model.EvalBatch{}).Count(&total)

	var list []model.EvalBatch
	database.DB.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list)

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"list": list, "total": total, "page": page, "size": size,
		// 当日评测花费与上限：超限时前端禁用「发起跑批」
		"budget": gin.H{
			"daily_spent": service.EvalDailySpent(),
			"daily_limit": service.EvalDailyCostLimit(),
			"exceeded":    service.EvalBudgetExceeded(),
		},
	}})
}

// GetEvalBatch 跑批详情（仅批次汇总）
func GetEvalBatch(c *gin.Context) {
	var batch model.EvalBatch
	if err := database.DB.First(&batch, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "批次不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": batch})
}

// ListEvalBatchResults 批次内单用例结果（分页，支持只看抽样 / 只看失败）
func ListEvalBatchResults(c *gin.Context) {
	page := queryInt(c, "page", 1, 0)
	size := queryInt(c, "size", 50, 200)

	q := database.DB.Model(&model.EvalCaseResult{}).Where("batch_id = ?", c.Param("id"))
	if c.Query("only_judged") == "1" {
		q = q.Where("judged = ?", true)
	}
	if c.Query("only_failed") == "1" {
		q = q.Where("final_passed = ?", false)
	}

	var total int64
	q.Count(&total)

	var list []model.EvalCaseResult
	q.Order("id ASC").Offset((page - 1) * size).Limit(size).Find(&list)

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"list": list, "total": total, "page": page, "size": size,
	}})
}

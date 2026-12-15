// Package controller 管理后台：内容配置（提示词 / 人格标签 / 测评题库 / 话题）
package controller

import (
	"net/http"
	"strings"

	"mini-app-backend/database"
	"mini-app-backend/model"
	"mini-app-backend/service"

	"github.com/gin-gonic/gin"
)

// ==================== 提示词片段 ====================

// ListPromptBlocks 提示词片段列表
func ListPromptBlocks(c *gin.Context) {
	var list []model.PromptBlock
	database.DB.Order("id ASC").Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": list})
}

// UpdatePromptBlock 更新提示词片段
func UpdatePromptBlock(c *gin.Context) {
	var block model.PromptBlock
	if err := database.DB.First(&block, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "片段不存在"})
		return
	}
	var req struct {
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	if strings.TrimSpace(req.Content) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "提示词内容不能为空"})
		return
	}
	block.Content = req.Content
	if strings.TrimSpace(req.Name) != "" {
		block.Name = req.Name
	}
	if err := database.DB.Save(&block).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "保存失败"})
		return
	}
	service.ReloadIPConfig()
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": block})
}

// ==================== 人格标签 ====================

// labelReq 人格标签写入请求
type labelReq struct {
	LabelKey    string `json:"label_key"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Scene       string `json:"scene"`
	Traits      string `json:"traits"`
	Advice      string `json:"advice"`
	Sort        int    `json:"sort"`
}

// ListPersonalityLabels 人格标签列表
func ListPersonalityLabels(c *gin.Context) {
	var list []model.PersonalityLabel
	database.DB.Order("sort ASC, id ASC").Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": list})
}

// CreatePersonalityLabel 新建人格标签
func CreatePersonalityLabel(c *gin.Context) {
	var req labelReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	req.LabelKey = strings.TrimSpace(req.LabelKey)
	if req.LabelKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "标识不能为空"})
		return
	}
	var cnt int64
	database.DB.Model(&model.PersonalityLabel{}).Where("label_key = ?", req.LabelKey).Count(&cnt)
	if cnt > 0 {
		c.JSON(http.StatusConflict, gin.H{"code": 409, "msg": "标识已存在"})
		return
	}
	label := model.PersonalityLabel{
		LabelKey:    req.LabelKey,
		Name:        req.Name,
		Description: req.Description,
		Scene:       req.Scene,
		Traits:      req.Traits,
		Advice:      req.Advice,
		Sort:        req.Sort,
	}
	if err := database.DB.Create(&label).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "创建失败"})
		return
	}
	service.ReloadIPConfig()
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": label})
}

// UpdatePersonalityLabel 更新人格标签
func UpdatePersonalityLabel(c *gin.Context) {
	var label model.PersonalityLabel
	if err := database.DB.First(&label, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "标签不存在"})
		return
	}
	var req labelReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	req.LabelKey = strings.TrimSpace(req.LabelKey)
	if req.LabelKey != "" && req.LabelKey != label.LabelKey {
		var cnt int64
		database.DB.Model(&model.PersonalityLabel{}).Where("label_key = ?", req.LabelKey).Count(&cnt)
		if cnt > 0 {
			c.JSON(http.StatusConflict, gin.H{"code": 409, "msg": "标识已存在"})
			return
		}
		label.LabelKey = req.LabelKey
	}
	label.Name = req.Name
	label.Description = req.Description
	label.Scene = req.Scene
	label.Traits = req.Traits
	label.Advice = req.Advice
	label.Sort = req.Sort
	if err := database.DB.Save(&label).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "保存失败"})
		return
	}
	service.ReloadIPConfig()
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": label})
}

// DeletePersonalityLabel 删除人格标签
func DeletePersonalityLabel(c *gin.Context) {
	var label model.PersonalityLabel
	if err := database.DB.First(&label, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "标签不存在"})
		return
	}
	database.DB.Delete(&label)
	service.ReloadIPConfig()
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// ==================== 测评题库 ====================

// questionReq 题目写入请求
type questionReq struct {
	Seq      int    `json:"seq"`
	Question string `json:"question" binding:"required"`
	OptionA  string `json:"option_a" binding:"required"`
	OptionB  string `json:"option_b" binding:"required"`
	OptionC  string `json:"option_c"`
}

// ListQuestions 题库列表
func ListQuestions(c *gin.Context) {
	var list []model.AssessmentQuestion
	database.DB.Order("seq ASC").Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": list})
}

// CreateQuestion 新建题目
func CreateQuestion(c *gin.Context) {
	var req questionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	var cnt int64
	database.DB.Model(&model.AssessmentQuestion{}).Where("seq = ?", req.Seq).Count(&cnt)
	if cnt > 0 {
		c.JSON(http.StatusConflict, gin.H{"code": 409, "msg": "题号已存在"})
		return
	}
	q := model.AssessmentQuestion{Seq: req.Seq, Question: req.Question, OptionA: req.OptionA, OptionB: req.OptionB, OptionC: req.OptionC}
	if err := database.DB.Create(&q).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "创建失败"})
		return
	}
	service.ReloadIPConfig()
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": q})
}

// UpdateQuestion 更新题目
func UpdateQuestion(c *gin.Context) {
	var q model.AssessmentQuestion
	if err := database.DB.First(&q, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "题目不存在"})
		return
	}
	var req questionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	if req.Seq != q.Seq {
		var cnt int64
		database.DB.Model(&model.AssessmentQuestion{}).Where("seq = ?", req.Seq).Count(&cnt)
		if cnt > 0 {
			c.JSON(http.StatusConflict, gin.H{"code": 409, "msg": "题号已存在"})
			return
		}
		q.Seq = req.Seq
	}
	q.Question = req.Question
	q.OptionA = req.OptionA
	q.OptionB = req.OptionB
	q.OptionC = req.OptionC
	if err := database.DB.Save(&q).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "保存失败"})
		return
	}
	service.ReloadIPConfig()
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": q})
}

// DeleteQuestion 删除题目
func DeleteQuestion(c *gin.Context) {
	var q model.AssessmentQuestion
	if err := database.DB.First(&q, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "题目不存在"})
		return
	}
	database.DB.Delete(&q)
	service.ReloadIPConfig()
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// ==================== 话题 ====================

// topicReq 话题写入请求
type topicReq struct {
	TopicKey    string `json:"topic_key"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Intro       string `json:"intro"`
	Placeholder string `json:"placeholder"`
	Greeting    string `json:"greeting"`
	Sort        int    `json:"sort"`
}

// ListTopics 话题列表
func ListTopics(c *gin.Context) {
	var list []model.IPTopic
	database.DB.Order("sort ASC, id ASC").Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": list})
}

// CreateTopic 新建话题
func CreateTopic(c *gin.Context) {
	var req topicReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	req.TopicKey = strings.TrimSpace(req.TopicKey)
	if req.TopicKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "标识不能为空"})
		return
	}
	var cnt int64
	database.DB.Model(&model.IPTopic{}).Where("topic_key = ?", req.TopicKey).Count(&cnt)
	if cnt > 0 {
		c.JSON(http.StatusConflict, gin.H{"code": 409, "msg": "标识已存在"})
		return
	}
	t := model.IPTopic{
		TopicKey:    req.TopicKey,
		Name:        req.Name,
		Description: req.Description,
		Intro:       req.Intro,
		Placeholder: req.Placeholder,
		Greeting:    req.Greeting,
		Sort:        req.Sort,
	}
	if err := database.DB.Create(&t).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "创建失败"})
		return
	}
	service.ReloadIPConfig()
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": t})
}

// UpdateTopic 更新话题
func UpdateTopic(c *gin.Context) {
	var t model.IPTopic
	if err := database.DB.First(&t, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "话题不存在"})
		return
	}
	var req topicReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	req.TopicKey = strings.TrimSpace(req.TopicKey)
	if req.TopicKey != "" && req.TopicKey != t.TopicKey {
		var cnt int64
		database.DB.Model(&model.IPTopic{}).Where("topic_key = ?", req.TopicKey).Count(&cnt)
		if cnt > 0 {
			c.JSON(http.StatusConflict, gin.H{"code": 409, "msg": "标识已存在"})
			return
		}
		t.TopicKey = req.TopicKey
	}
	t.Name = req.Name
	t.Description = req.Description
	t.Intro = req.Intro
	t.Placeholder = req.Placeholder
	t.Greeting = req.Greeting
	t.Sort = req.Sort
	if err := database.DB.Save(&t).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "保存失败"})
		return
	}
	service.ReloadIPConfig()
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": t})
}

// DeleteTopic 删除话题
func DeleteTopic(c *gin.Context) {
	var t model.IPTopic
	if err := database.DB.First(&t, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "话题不存在"})
		return
	}
	database.DB.Delete(&t)
	service.ReloadIPConfig()
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

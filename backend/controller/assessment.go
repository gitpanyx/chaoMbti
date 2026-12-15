// Package controller 潮汕人格测评记录控制器
package controller

import (
	"encoding/json"
	"net/http"
	"sort"
	"time"

	"github.com/gin-gonic/gin"

	"mini-app-backend/config"
	"mini-app-backend/database"
	"mini-app-backend/model"
	"mini-app-backend/service"
)

// scoreItem 单项人格维度得分
type scoreItem struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Score int    `json:"score"`
}

// assessmentDTO 返回给前端的测评记录（已解析分数）
type assessmentDTO struct {
	ID           uint        `json:"id"`
	Label        string      `json:"label"`
	Name         string      `json:"name"`
	Secondary    string      `json:"secondary"`
	ScoreDetails []scoreItem `json:"score_details"`
	CreatedAt    time.Time   `json:"created_at"`
}

// CreateAssessment 保存一次人格测评结果（需登录）
func CreateAssessment(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req struct {
		Label     string                     `json:"label" binding:"required"`
		Name      string                     `json:"name"`
		Secondary string                     `json:"secondary"`
		Scores    map[string]int             `json:"scores"`
		Answers   []config.PersonalityAnswer `json:"answers"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "invalid params: " + err.Error()})
		return
	}

	scoresJSON, _ := json.Marshal(req.Scores)
	answersJSON, _ := json.Marshal(req.Answers)

	a := model.Assessment{
		UserID:    userID,
		Label:     req.Label,
		Name:      req.Name,
		Secondary: req.Secondary,
		Scores:    string(scoresJSON),
		Answers:   string(answersJSON),
	}
	if err := database.DB.Create(&a).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "save failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": a})
}

// ListAssessments 获取当前用户的人格档案（按时间倒序）
func ListAssessments(c *gin.Context) {
	userID := c.GetUint("user_id")

	var list []model.Assessment
	if err := database.DB.Where("user_id = ?", userID).Order("id desc").Limit(50).Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "query failed"})
		return
	}

	dtos := make([]assessmentDTO, 0, len(list))
	for _, a := range list {
		var scores map[string]int
		_ = json.Unmarshal([]byte(a.Scores), &scores)
		dtos = append(dtos, assessmentDTO{
			ID:           a.ID,
			Label:        a.Label,
			Name:         a.Name,
			Secondary:    a.Secondary,
			ScoreDetails: topScores(scores, 5),
			CreatedAt:    a.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": dtos}})
}

// topScores 取分数最高的前 n 项
func topScores(scores map[string]int, n int) []scoreItem {
	labelMap := service.IPContentSnapshot().LabelMap
	items := make([]scoreItem, 0, len(scores))
	for k, v := range scores {
		name := k
		if info, ok := labelMap[k]; ok {
			name = info.Name
		}
		items = append(items, scoreItem{Type: k, Name: name, Score: v})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Score > items[j].Score })
	if len(items) > n {
		items = items[:n]
	}
	return items
}

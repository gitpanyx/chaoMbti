// Package controller 管理后台：测评 / 合盘记录查看
package controller

import (
	"net/http"
	"strconv"
	"strings"

	"mini-app-backend/database"
	"mini-app-backend/model"
	"mini-app-backend/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// assessmentItem 测评记录行 + 可读用户名
type assessmentItem struct {
	model.Assessment
	UserName string `json:"user_name"`
}

// relationItem 合盘记录行 + 可读用户名
type relationItem struct {
	model.Relation
	UserName string `json:"user_name"`
}

// userName 把用户 ID 解析为可读名称（昵称 / 手机号 / 兜底）
func userName(id uint) string {
	key := "u:" + strconv.Itoa(int(id))
	name, _ := displayName(key, fillNames([]string{key}))
	return name
}

// ListAdminAssessments 测评记录列表（分页，支持按用户 / 人格标签筛选）
func ListAdminAssessments(c *gin.Context) {
	page := queryInt(c, "page", 1, 0)
	size := queryInt(c, "size", 20, 100)

	q := database.DB.Model(&model.Assessment{})
	if uid := strings.TrimSpace(c.Query("user_id")); uid != "" {
		q = q.Where("user_id = ?", uid)
	}
	if label := strings.TrimSpace(c.Query("label")); label != "" {
		q = q.Where("label = ?", label)
	}
	q = applyRecordDateRange(q, c)

	var total int64
	q.Count(&total)

	var rows []model.Assessment
	q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows)

	// 批量解析用户名，避免逐行查库
	keys := make([]string, 0, len(rows))
	for _, r := range rows {
		keys = append(keys, "u:"+strconv.Itoa(int(r.UserID)))
	}
	names := fillNames(keys)

	list := make([]assessmentItem, 0, len(rows))
	for _, r := range rows {
		name, _ := displayName("u:"+strconv.Itoa(int(r.UserID)), names)
		list = append(list, assessmentItem{Assessment: r, UserName: name})
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"list": list, "total": total, "page": page, "size": size,
	}})
}

// GetAdminAssessment 单条测评记录详情（含完整作答与得分）
func GetAdminAssessment(c *gin.Context) {
	var a model.Assessment
	if err := database.DB.First(&a, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "记录不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"record": a, "user_name": userName(a.UserID),
	}})
}

// ListAdminRelations 合盘记录列表（分页，支持按用户 / 标签筛选）
func ListAdminRelations(c *gin.Context) {
	page := queryInt(c, "page", 1, 0)
	size := queryInt(c, "size", 20, 100)

	q := database.DB.Model(&model.Relation{})
	if uid := strings.TrimSpace(c.Query("user_id")); uid != "" {
		q = q.Where("user_id = ?", uid)
	}
	// label 命中我方或对方任一人格类型
	if label := strings.TrimSpace(c.Query("label")); label != "" {
		q = q.Where("my_label = ? OR partner_label = ?", label, label)
	}
	q = applyRecordDateRange(q, c)

	var total int64
	q.Count(&total)

	var rows []model.Relation
	q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows)

	keys := make([]string, 0, len(rows))
	for _, r := range rows {
		keys = append(keys, "u:"+strconv.Itoa(int(r.UserID)))
	}
	names := fillNames(keys)

	list := make([]relationItem, 0, len(rows))
	for _, r := range rows {
		name, _ := displayName("u:"+strconv.Itoa(int(r.UserID)), names)
		list = append(list, relationItem{Relation: r, UserName: name})
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"list": list, "total": total, "page": page, "size": size,
	}})
}

// labelCount 人格类型分布行
type labelCount struct {
	Label string `json:"label"`
	Count int64  `json:"count"`
}

// AdminRecordsSummary 记录概览：总量、今日新增、参与人数、人格分布、平均契合度
func AdminRecordsSummary(c *gin.Context) {
	var assessmentTotal, relationTotal, assessmentUsers int64
	database.DB.Model(&model.Assessment{}).Count(&assessmentTotal)
	database.DB.Model(&model.Relation{}).Count(&relationTotal)
	database.DB.Model(&model.Assessment{}).Distinct("user_id").Count(&assessmentUsers)

	today := service.TodayDate()
	var assessmentToday, relationToday int64
	database.DB.Model(&model.Assessment{}).Where("DATE(created_at) = ?", today).Count(&assessmentToday)
	database.DB.Model(&model.Relation{}).Where("DATE(created_at) = ?", today).Count(&relationToday)

	var dist []labelCount
	database.DB.Model(&model.Assessment{}).
		Select("label, COUNT(*) AS count").
		Group("label").Order("count DESC").Limit(10).Scan(&dist)

	var avgScore float64
	database.DB.Model(&model.Relation{}).Select("COALESCE(AVG(score),0)").Scan(&avgScore)

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"assessment_total": assessmentTotal,
		"relation_total":   relationTotal,
		"assessment_users": assessmentUsers,
		"assessment_today": assessmentToday,
		"relation_today":   relationToday,
		"avg_score":        avgScore,
		"labels":           dist,
	}})
}

// applyRecordDateRange 依据可选的 from/to（YYYY-MM-DD）过滤记录创建时间
func applyRecordDateRange(q *gorm.DB, c *gin.Context) *gorm.DB {
	if from := strings.TrimSpace(c.Query("from")); from != "" {
		q = q.Where("created_at >= ?", from)
	}
	if to := strings.TrimSpace(c.Query("to")); to != "" {
		q = q.Where("created_at <= ?", to+" 23:59:59")
	}
	return q
}

// Package controller 管理后台：用户管理接口
package controller

import (
	"net/http"
	"strconv"
	"strings"

	"mini-app-backend/database"
	"mini-app-backend/model"

	"github.com/gin-gonic/gin"
)

// queryInt 读取整型 query 参数，非法或越界时回退到默认值
func queryInt(c *gin.Context, key string, def, max int) int {
	n, err := strconv.Atoi(c.Query(key))
	if err != nil || n <= 0 {
		n = def
	}
	if max > 0 && n > max {
		n = max
	}
	return n
}

// ListAdminUsers 用户分页列表，支持按昵称 / 手机号模糊搜索
func ListAdminUsers(c *gin.Context) {
	page := queryInt(c, "page", 1, 0)
	size := queryInt(c, "size", 20, 100)
	keyword := strings.TrimSpace(c.Query("keyword"))

	q := database.DB.Model(&model.User{})
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("nickname LIKE ? OR phone LIKE ?", like, like)
	}

	var total int64
	q.Count(&total)

	var users []model.User
	q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&users)

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"list": users, "total": total, "page": page, "size": size,
	}})
}

// GetAdminUser 用户详情，附带测评 / 合盘记录数
func GetAdminUser(c *gin.Context) {
	id := c.Param("id")

	var user model.User
	if err := database.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "用户不存在"})
		return
	}

	var assessmentCount, relationCount int64
	database.DB.Model(&model.Assessment{}).Where("user_id = ?", user.ID).Count(&assessmentCount)
	database.DB.Model(&model.Relation{}).Where("user_id = ?", user.ID).Count(&relationCount)

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"user":             user,
		"assessment_count": assessmentCount,
		"relation_count":   relationCount,
	}})
}

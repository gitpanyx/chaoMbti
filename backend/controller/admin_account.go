// Package controller 管理后台：管理员账号管理
package controller

import (
	"net/http"
	"strings"

	"mini-app-backend/database"
	"mini-app-backend/model"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// ListAdmins 管理员列表
func ListAdmins(c *gin.Context) {
	var admins []model.Admin
	database.DB.Order("id ASC").Find(&admins)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": admins})
}

// adminCreateReq 新建管理员请求
type adminCreateReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Nickname string `json:"nickname"`
	RoleKey  string `json:"role_key"`
}

// CreateAdmin 新建管理员
func CreateAdmin(c *gin.Context) {
	var req adminCreateReq
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Password) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误（密码至少 8 位）"})
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	var cnt int64
	database.DB.Model(&model.Admin{}).Where("username = ?", req.Username).Count(&cnt)
	if cnt > 0 {
		c.JSON(http.StatusConflict, gin.H{"code": 409, "msg": "账号已存在"})
		return
	}
	if req.RoleKey == "" {
		req.RoleKey = "viewer"
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "密码加密失败"})
		return
	}
	admin := model.Admin{Username: req.Username, PasswordHash: string(hash), Nickname: req.Nickname, RoleKey: req.RoleKey, Status: 1}
	if err := database.DB.Create(&admin).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "创建失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": admin})
}

// adminUpdateReq 更新管理员请求
type adminUpdateReq struct {
	Nickname string `json:"nickname"`
	RoleKey  string `json:"role_key"`
	Status   *int   `json:"status"`
}

// UpdateAdmin 更新管理员（禁止停用/降级自己）
func UpdateAdmin(c *gin.Context) {
	var admin model.Admin
	if err := database.DB.First(&admin, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "管理员不存在"})
		return
	}
	var req adminUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	cur, _ := c.Get("admin_id")
	curID, _ := cur.(uint)
	if admin.ID == curID {
		if req.Status != nil && *req.Status != 1 {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "不能停用当前登录账号"})
			return
		}
		if req.RoleKey != "" && req.RoleKey != "super" {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "不能降级当前登录账号"})
			return
		}
	}
	if req.Nickname != "" {
		admin.Nickname = req.Nickname
	}
	if req.RoleKey != "" {
		admin.RoleKey = req.RoleKey
	}
	if req.Status != nil {
		admin.Status = *req.Status
	}
	database.DB.Save(&admin)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": admin})
}

// adminPwdReq 重置密码请求
type adminPwdReq struct {
	Password string `json:"password" binding:"required"`
}

// ResetAdminPassword 重置管理员密码
func ResetAdminPassword(c *gin.Context) {
	var admin model.Admin
	if err := database.DB.First(&admin, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "管理员不存在"})
		return
	}
	var req adminPwdReq
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Password) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "密码至少 8 位"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "密码加密失败"})
		return
	}
	database.DB.Model(&admin).Update("password_hash", string(hash))
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// DeleteAdmin 删除管理员（禁止删自己、禁止删最后一个 super）
func DeleteAdmin(c *gin.Context) {
	var admin model.Admin
	if err := database.DB.First(&admin, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "管理员不存在"})
		return
	}
	cur, _ := c.Get("admin_id")
	curID, _ := cur.(uint)
	if admin.ID == curID {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "不能删除当前登录账号"})
		return
	}
	if admin.RoleKey == "super" {
		var superCnt int64
		database.DB.Model(&model.Admin{}).Where("role_key = ?", "super").Count(&superCnt)
		if superCnt <= 1 {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "至少保留一个超级管理员"})
			return
		}
	}
	database.DB.Delete(&admin)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// Package controller 管理后台：角色与权限管理
package controller

import (
	"encoding/json"
	"net/http"
	"strings"

	"mini-app-backend/database"
	"mini-app-backend/model"
	"mini-app-backend/service"

	"github.com/gin-gonic/gin"
)

// ListPermissions 返回权限目录
func ListPermissions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": service.PermissionCatalog})
}

// ListRoles 角色列表
func ListRoles(c *gin.Context) {
	var roles []model.Role
	database.DB.Order("id ASC").Find(&roles)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": roles})
}

// roleReq 角色写入请求
type roleReq struct {
	Key         string   `json:"key"`
	Name        string   `json:"name" binding:"required"`
	Permissions []string `json:"permissions"`
}

// sanitizePermissions 过滤非法权限 key
func sanitizePermissions(in []string) []string {
	out := make([]string, 0, len(in))
	for _, k := range in {
		if service.PermissionExists(k) {
			out = append(out, k)
		}
	}
	return out
}

// CreateRole 新建角色
func CreateRole(c *gin.Context) {
	var req roleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	req.Key = strings.TrimSpace(req.Key)
	if req.Key == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "角色标识不能为空"})
		return
	}
	var cnt int64
	database.DB.Model(&model.Role{}).Where("`key` = ?", req.Key).Count(&cnt)
	if cnt > 0 {
		c.JSON(http.StatusConflict, gin.H{"code": 409, "msg": "角色标识已存在"})
		return
	}
	perms, _ := json.Marshal(sanitizePermissions(req.Permissions))
	role := model.Role{Key: req.Key, Name: req.Name, Permissions: string(perms), Builtin: false}
	if err := database.DB.Create(&role).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "创建失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": role})
}

// UpdateRole 更新角色（内置角色仅允许改名称与权限）
func UpdateRole(c *gin.Context) {
	var role model.Role
	if err := database.DB.First(&role, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "角色不存在"})
		return
	}
	var req roleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}
	role.Name = req.Name
	if role.Key != "super" {
		perms, _ := json.Marshal(sanitizePermissions(req.Permissions))
		role.Permissions = string(perms)
	}
	database.DB.Save(&role)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": role})
}

// DeleteRole 删除角色（内置角色禁止）
func DeleteRole(c *gin.Context) {
	var role model.Role
	if err := database.DB.First(&role, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "角色不存在"})
		return
	}
	if role.Builtin {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "内置角色不可删除"})
		return
	}
	var used int64
	database.DB.Model(&model.Admin{}).Where("role_key = ?", role.Key).Count(&used)
	if used > 0 {
		c.JSON(http.StatusConflict, gin.H{"code": 409, "msg": "仍有管理员使用该角色，无法删除"})
		return
	}
	database.DB.Delete(&role)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// Package middleware 基于角色的权限校验中间件
package middleware

import (
	"net/http"

	"mini-app-backend/database"
	"mini-app-backend/model"
	"mini-app-backend/service"

	"github.com/gin-gonic/gin"
)

// RequirePermission 校验当前管理员是否拥有指定权限（super 角色恒放行）
func RequirePermission(key string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleKey := c.GetString("admin_role")
		if roleKey == "" {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "需要管理员权限"})
			c.Abort()
			return
		}
		if roleKey == "super" {
			c.Next()
			return
		}
		var role model.Role
		if err := database.DB.Where("`key` = ?", roleKey).First(&role).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "角色不存在"})
			c.Abort()
			return
		}
		if !service.HasPermission(service.ParsePermissions(role.Permissions), key) {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "无权限访问"})
			c.Abort()
			return
		}
		c.Next()
	}
}

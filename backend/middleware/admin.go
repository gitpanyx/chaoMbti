// Package middleware 管理后台鉴权中间件
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireAdmin 仅放行携带有效管理员身份（role=admin 且存在 admin_id）的请求
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("auth_role") != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "需要管理员权限"})
			c.Abort()
			return
		}
		if _, ok := c.Get("admin_id"); !ok {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "需要管理员权限"})
			c.Abort()
			return
		}
		c.Next()
	}
}

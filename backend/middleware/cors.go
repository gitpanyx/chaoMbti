// Package middleware 提供 CORS 跨域和 JWT 鉴权中间件
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Cors 返回 CORS 中间件，允许所有来源的跨域请求（开发环境使用）
func Cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")

		// 预检请求直接返回 204
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// Auth 返回 JWT 鉴权中间件，校验 Authorization 头中的 Bearer Token
func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 提取 Bearer Token
		tokenStr := c.GetHeader("Authorization")
		if tokenStr == "" || !strings.HasPrefix(tokenStr, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "unauthorized"})
			c.Abort()
			return
		}

		// 解析并验证 JWT（仅接受 HS256，防止算法混淆攻击）
		token, err := jwt.Parse(strings.TrimPrefix(tokenStr, "Bearer "), func(t *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		}, jwt.WithValidMethods([]string{"HS256"}))
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "invalid token"})
			c.Abort()
			return
		}

		// 将 user_id 写入上下文，供后续 handler 使用
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			if id, ok := claims["user_id"].(float64); ok {
				c.Set("user_id", uint(id))
			}
			if role, ok := claims["role"].(string); ok {
				c.Set("auth_role", role)
			}
			if aid, ok := claims["admin_id"].(float64); ok {
				c.Set("admin_id", uint(aid))
			}
			if ar, ok := claims["admin_role"].(string); ok {
				c.Set("admin_role", ar)
			}
		}
		c.Next()
	}
}

// OptionalAuth 可选鉴权中间件：有合法 Token 则注入 user_id，无 Token 也放行。
// 用于 AI 聊天等接口——登录用户按用户维度做配额，未登录按 IP 维度兜底。
func OptionalAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := c.GetHeader("Authorization")
		if tokenStr != "" && strings.HasPrefix(tokenStr, "Bearer ") {
			if token, err := jwt.Parse(strings.TrimPrefix(tokenStr, "Bearer "), func(t *jwt.Token) (interface{}, error) {
				return []byte(secret), nil
			}, jwt.WithValidMethods([]string{"HS256"})); err == nil && token.Valid {
				if claims, ok := token.Claims.(jwt.MapClaims); ok {
					if id, ok := claims["user_id"].(float64); ok {
						c.Set("user_id", uint(id))
					}
					if role, ok := claims["role"].(string); ok {
						c.Set("auth_role", role)
					}
				}
			}
		}
		c.Next()
	}
}

// RequireNonGuest keeps anonymous accounts away from administrative endpoints.
func RequireNonGuest() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("auth_role") == "guest" {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "guest accounts cannot access this endpoint"})
			c.Abort()
			return
		}
		c.Next()
	}
}

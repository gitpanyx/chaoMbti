// Package controller 管理后台：管理员登录与身份查询
package controller

import (
	"net/http"
	"os"
	"time"

	"mini-app-backend/database"
	"mini-app-backend/model"
	"mini-app-backend/service"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type adminLoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AdminLogin 管理员登录：bcrypt 校验通过后签发管理员专用 JWT
func AdminLogin(c *gin.Context) {
	var req adminLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}

	var admin model.Admin
	if err := database.DB.Where("username = ?", req.Username).First(&admin).Error; err != nil {
		// 统一文案，避免暴露账号是否存在
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "账号或密码错误"})
		return
	}
	if admin.Status != 1 {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "账号已停用"})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "账号或密码错误"})
		return
	}

	token, err := signAdminToken(admin.ID, admin.RoleKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "Token 签发失败"})
		return
	}

	now := time.Now()
	database.DB.Model(&admin).Update("last_login_at", now)

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "登录成功",
		"data": gin.H{
			"token": token,
			"admin": gin.H{"id": admin.ID, "username": admin.Username, "nickname": admin.Nickname, "role_key": admin.RoleKey},
		},
	})
}

// signAdminToken 签发管理员专用 JWT（独立 claim，不含 user_id，与 C 端 token 不通用）
func signAdminToken(adminID uint, roleKey string) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "mini-app-secret-key"
	}
	claims := jwt.MapClaims{
		"admin_id":   adminID,
		"role":       "admin",
		"admin_role": roleKey,
		"aud":        "admin",
		"exp":        time.Now().Add(2 * time.Hour).Unix(),
		"iat":        time.Now().Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// resolvePermissions 返回管理员的有效权限集合（super 返回全部）
func resolvePermissions(roleKey string) []string {
	if roleKey == "super" {
		return service.AllPermissionKeys()
	}
	var role model.Role
	if err := database.DB.Where("`key` = ?", roleKey).First(&role).Error; err != nil {
		return []string{}
	}
	return service.ParsePermissions(role.Permissions)
}

// AdminMe 返回当前登录管理员信息
func AdminMe(c *gin.Context) {
	v, ok := c.Get("admin_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	id, _ := v.(uint)

	var admin model.Admin
	if err := database.DB.First(&admin, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "管理员不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"id":          admin.ID,
		"username":    admin.Username,
		"nickname":    admin.Nickname,
		"role_key":    admin.RoleKey,
		"permissions": resolvePermissions(admin.RoleKey),
	}})
}

// AdminDevAccess 开发者模式访问探测：路由已用 RequirePermission("dev:access") 守卫，
// 能进到这里即代表当前管理员拥有开发者模式权限（super 恒通过）。供移动端 H5 前端显隐开发者模式入口。
func AdminDevAccess(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"access":   true,
		"role_key": c.GetString("admin_role"),
	}})
}

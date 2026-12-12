// Package controller 微信小程序登录控制器
package controller

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
	"mini-app-backend/database"
	"mini-app-backend/model"
)

// WxLoginRequest 微信登录请求
type WxLoginRequest struct {
	Code string `json:"code" binding:"required"`
}

// WxCode2SessionResponse 微信 code2Session 响应
type WxCode2SessionResponse struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

// HandleWxLogin 微信小程序静默登录
func HandleWxLogin(c *gin.Context) {
	var req WxLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "缺少 code 参数"})
		return
	}

	// 1. 调用微信 code2Session 接口
	appID := os.Getenv("WX_APPID")
	appSecret := os.Getenv("WX_SECRET")

	// 如果未配置微信 AppID/Secret，使用模拟模式（开发环境）
	if appID == "" || appSecret == "" {
		handleMockLogin(c, req.Code)
		return
	}

	url := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		appID, appSecret, req.Code,
	)

	resp, err := http.Get(url)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"code": 502, "msg": "微信服务调用失败"})
		return
	}
	defer resp.Body.Close()

	var wxResp WxCode2SessionResponse
	body, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(body, &wxResp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "解析微信响应失败"})
		return
	}

	if wxResp.ErrCode != 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"msg":     "微信登录失败",
			"errCode": wxResp.ErrCode,
			"errMsg":  wxResp.ErrMsg,
		})
		return
	}

	// 2. 查找或创建用户
	db := database.DB
	var user model.User
	result := db.Where("open_id = ?", wxResp.OpenID).First(&user)

	isNewUser := false
	if result.Error == gorm.ErrRecordNotFound {
		// 新用户，创建账号
		user = model.User{
			OpenID:   &wxResp.OpenID,
			Nickname: fmt.Sprintf("用户%s", wxResp.OpenID[len(wxResp.OpenID)-6:]),
		}
		if err := db.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "创建用户失败"})
			return
		}
		isNewUser = true
	} else if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "数据库查询失败"})
		return
	}

	// 3. 签发 JWT Token
	token, err := generateJWT(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "Token 签发失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":      200,
		"msg":       "登录成功",
		"token":     token,
		"isNewUser": isNewUser,
		"userID":    user.ID,
		"openID":    wxResp.OpenID,
	})
}

// 模拟登录模式（开发环境用）
func handleMockLogin(c *gin.Context, code string) {
	// 使用 code 生成一个固定的 mock openid
	mockOpenID := fmt.Sprintf("mock_openid_%s", code)

	db := database.DB
	var user model.User
	result := db.Where("open_id = ?", mockOpenID).First(&user)

	isNewUser := false
	if result.Error == gorm.ErrRecordNotFound {
		user = model.User{
			OpenID:   &mockOpenID,
			Nickname: "测试用户",
		}
		if err := db.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "创建用户失败"})
			return
		}
		isNewUser = true
	} else if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "数据库查询失败"})
		return
	}

	token, err := generateJWT(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "Token 签发失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":      200,
		"msg":       "模拟登录成功",
		"token":     token,
		"isNewUser": isNewUser,
		"userID":    user.ID,
		"openID":    mockOpenID,
	})
}

// 生成 JWT Token
func generateJWT(userID uint) (string, error) {
	return generateJWTWithRole(userID, "user")
}

func generateJWTWithRole(userID uint, role string) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "mini-app-secret-key"
	}

	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(7 * 24 * time.Hour).Unix(), // 7 天过期
		"iat":     time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// RefreshToken 刷新 Token
func RefreshToken(c *gin.Context) {
	// 从 JWT 中间件获取 user_id
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	// 签发新 token
	role := c.GetString("auth_role")
	if role == "" {
		role = "user"
	}
	newToken, err := generateJWTWithRole(userID.(uint), role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "Token 刷新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":  200,
		"token": newToken,
	})
}

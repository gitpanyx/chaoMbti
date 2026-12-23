// Package controller 短信验证码登录 / 手机号绑定控制器
package controller

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"mini-app-backend/config"
	"mini-app-backend/database"
	"mini-app-backend/model"
	"mini-app-backend/service"
)

// SendSmsCode 下发短信验证码（公开接口，内置重发间隔与每日上限防刷）
func SendSmsCode(c *gin.Context) {
	var req struct {
		Phone string `json:"phone" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "手机号不能为空"})
		return
	}

	phone := strings.TrimSpace(req.Phone)
	if !service.PhonePattern.MatchString(phone) {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "手机号格式不正确"})
		return
	}

	cfg := config.Load()
	// Mock 服务商不会真正发送短信，生产环境直接拒绝，避免用户永远收不到码。
	if cfg.SMS.Provider == "" || cfg.SMS.Provider == "mock" {
		if cfg.AppEnv == "production" {
			c.JSON(http.StatusServiceUnavailable, gin.H{"code": 503, "msg": "短信服务暂未开通"})
			return
		}
	}

	code, err := service.SendSmsCode(phone, cfg.SMS)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}

	data := gin.H{"ttl": cfg.SMS.CodeTTLSeconds}
	// 非生产环境回显验证码，方便本地/测试环境联调（生产环境不下发该字段）
	if cfg.AppEnv != "production" {
		data["debugCode"] = code
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": data})
}

// SmsLogin 手机号 + 验证码登录。
// 若请求携带游客 Token，则把手机号绑定到该游客账号（升级为正式用户）；
// 否则按手机号查找已有账号登录，找不到则新建账号。
func SmsLogin(c *gin.Context) {
	var req struct {
		Phone string `json:"phone" binding:"required"`
		Code  string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "手机号与验证码不能为空"})
		return
	}

	phone := strings.TrimSpace(req.Phone)
	if !service.PhonePattern.MatchString(phone) {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "手机号格式不正确"})
		return
	}
	if err := service.VerifySmsCode(phone, strings.TrimSpace(req.Code)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}

	db := database.DB
	var user model.User
	err := db.Where("phone = ?", phone).First(&user).Error

	bound := false
	switch {
	case err == nil:
		// 该手机号已有账号：直接登录（不合并当前游客数据）
	case errors.Is(err, gorm.ErrRecordNotFound):
		user, bound, err = bindOrCreateByPhone(c, db, phone)
		if err != nil {
			c.JSON(http.StatusConflict, gin.H{"code": 409, "msg": err.Error()})
			return
		}
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "查询用户失败"})
		return
	}

	token, err := generateJWTWithRole(user.ID, "user")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "Token 签发失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "ok",
		"data": gin.H{
			"token":  token,
			"userID": user.ID,
			"bound":  bound,
			"user":   user,
		},
	})
}

// bindOrCreateByPhone 把手机号绑定到当前登录（游客）账号；无当前账号则新建。
func bindOrCreateByPhone(c *gin.Context, db *gorm.DB, phone string) (model.User, bool, error) {
	var user model.User

	if curID := c.GetUint("user_id"); curID > 0 {
		if err := db.First(&user, curID).Error; err != nil {
			return user, false, errors.New("当前账号不存在")
		}
		if user.Phone != nil && *user.Phone != phone {
			return user, false, errors.New("当前账号已绑定其它手机号")
		}
		if user.Phone == nil {
			if err := db.Model(&model.User{}).Where("id = ?", user.ID).Update("phone", phone).Error; err != nil {
				return user, false, errors.New("手机号绑定失败")
			}
			user.Phone = &phone
			return user, true, nil
		}
		return user, false, nil
	}

	// 默认昵称取手机尾号，便于同一人多个账号区分（phone 已在入口校验为 11 位）
	user = model.User{Phone: &phone, Nickname: "后生仔 " + phone[len(phone)-4:]}
	if err := db.Create(&user).Error; err != nil {
		return user, false, errors.New("账号创建失败")
	}
	return user, true, nil
}

package controller

import (
	"net/http"
	"regexp"
	"strings"

	"mini-app-backend/database"
	"mini-app-backend/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type guestLoginRequest struct {
	GuestID string `json:"guest_id" binding:"required"`
}

var guestIDPattern = regexp.MustCompile(`^[a-f0-9]{32}$`)

// GuestLogin creates or resumes an anonymous account tied to a browser-generated ID.
func GuestLogin(c *gin.Context) {
	var req guestLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "guest_id is required"})
		return
	}

	guestID := strings.TrimSpace(req.GuestID)
	if !guestIDPattern.MatchString(guestID) {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "invalid guest_id"})
		return
	}

	var user model.User
	err := database.DB.Where("guest_id = ?", guestID).First(&user).Error
	if err == gorm.ErrRecordNotFound {
		newUser := model.User{
			GuestID:  &guestID,
			Nickname: "游客",
		}
		if err := database.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "guest_id"}},
			DoNothing: true,
		}).Create(&newUser).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "guest account creation failed"})
			return
		}
		err = database.DB.Where("guest_id = ?", guestID).First(&user).Error
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "guest account lookup failed"})
		return
	}

	token, err := generateJWTWithRole(user.ID, "guest")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "token creation failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":   0,
		"msg":    "guest login ok",
		"token":  token,
		"userID": user.ID,
		"guest":  true,
	})
}

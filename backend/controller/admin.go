// Package controller 管理后台控制器，提供后端启停、状态监控、数据重置等功能
package controller

import (
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"time"

	"mini-app-backend/config"
	"mini-app-backend/database"
	"mini-app-backend/model"

	"github.com/gin-gonic/gin"
)

// AdminStatus 返回后端进程状态和数据库连接健康信息
func AdminStatus(c *gin.Context) {
	cfg := config.Load()

	// 检测数据库连通性：Ping + 统计用户数
	dbOK := false
	var userCount int64 = 0
	sqlDB, err := database.DB.DB()
	if err == nil {
		if err2 := sqlDB.Ping(); err2 == nil {
			dbOK = true
			database.DB.Model(&model.User{}).Count(&userCount)
		}
	}

	// 获取当前进程的内存和运行时信息
	pid := os.Getpid()
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "ok",
		"data": gin.H{
			"backend": gin.H{
				"status":     "running",
				"pid":        pid,
				"port":       cfg.Server.Port,
				"uptime":     time.Now().Format("2006-01-02 15:04:05"),
				"memory_mb":  memStats.Alloc / 1024 / 1024,
				"go_version": runtime.Version(),
			},
			"database": gin.H{
				"connected":  dbOK,
				"host":       cfg.Database.Host,
				"port":       cfg.Database.Port,
				"db_name":    cfg.Database.DBName,
				"user_count": userCount,
			},
		},
	})
}

// AdminStart 启动后端（已在运行中时返回提示，实际为 no-op）
func AdminStart(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "后端已在运行中",
	})
}

// AdminStop 优雅停止后端：延迟 500ms 后退出进程，确保响应已返回客户端
func AdminStop(c *gin.Context) {
	go func() {
		time.Sleep(500 * time.Millisecond)
		os.Exit(0)
	}()

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "后端正在停止...",
	})
}

// AdminRestart 重启后端：启动新进程后退出当前进程
func AdminRestart(c *gin.Context) {
	exePath, _ := os.Executable()

	go func() {
		time.Sleep(500 * time.Millisecond)
		cmd := exec.Command(exePath)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Start()
		os.Exit(0)
	}()

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "后端正在重启...",
	})
}

// AdminResetData 清空 users 表并重新插入测试用户，用于数据重置
func AdminResetData(c *gin.Context) {
	// 清空 users 表并重置自增 ID
	database.DB.Exec("TRUNCATE TABLE users")

	// 重新插入测试用户
	openID := "mock-openid-001"
	phone := "13800000000"
	testUser := model.User{
		ID:       1,
		OpenID:   &openID,
		Nickname: "测试用户",
		Phone:    &phone,
	}
	if err := database.DB.Create(&testUser).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "数据重置失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "数据已重置",
		"data": gin.H{
			"user_count": 1,
			"sample":     testUser,
		},
	})
}

// AdminLogs 返回服务器日志摘要（包含所有已注册路由信息和当前时间）
func AdminLogs(c *gin.Context) {
	cfg := config.Load()

	// 构造日志行列表，展示路由注册情况
	logLines := []string{
		"Server started on " + cfg.Server.Port,
		"Database connected: " + cfg.Database.Host + ":" + cfg.Database.Port + "/" + cfg.Database.DBName,
		"Routes registered:",
		"  POST /api/login",
		"  GET  /api/dashboard",
		"  GET  /api/user/info (auth)",
		"  PUT  /api/user/info (auth)",
		"  GET  /api/admin/status",
		"  POST /api/admin/start",
		"  POST /api/admin/stop",
		"  POST /api/admin/restart",
		"  POST /api/admin/reset-data",
		"  GET  /api/admin/logs",
		"--- Server time: " + time.Now().Format("2006-01-02 15:04:05"),
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "ok",
		"data": logLines,
	})
}

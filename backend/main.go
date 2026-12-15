// Package main 小程序后端服务入口，负责启动 Gin HTTP 服务器
package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"

	"mini-app-backend/config"
	"mini-app-backend/database"
	"mini-app-backend/router"
	"mini-app-backend/service"
)

// main 程序主入口：加载配置 → 初始化数据库 → 注册路由 → 启动服务
func main() {
	// 0. 自动判断运行环境：由系统环境变量 APP_ENV 决定，默认 development
	//    - development：本地开发，读取 .env.development
	//    - production ：正式部署，读取 .env.production（真实域名/库）
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}
	// godotenv 不会覆盖已存在的系统环境变量，因此生产可用真实系统变量覆盖文件配置
	if err := godotenv.Load(".env." + env); err != nil {
		// 回退到通用 .env（兼容旧用法）
		if err := godotenv.Load(); err != nil {
			log.Printf("Warning: env file(.env.%s / .env) not found, using system environment variables only", env)
		}
	}
	log.Printf("Running in %s mode", env)

	// 1. 加载环境变量与默认配置
	cfg := config.Load()

	// 2. 连接数据库并执行自动迁移、种子数据
	database.Init(cfg)

	// 2.1 加载内容配置（人格标签/题库/话题/提示词片段）到内存缓存
	service.LoadIPConfig()

	// 2.2 启动 AI 调用明细的保留期清理
	service.StartAICallLogRetention()

	// 3. 注册所有 API 路由
	r := router.Setup()

	// 4. 启动 HTTP 服务
	log.Printf("Server starting on %s", cfg.Server.Port)
	if err := r.Run(cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

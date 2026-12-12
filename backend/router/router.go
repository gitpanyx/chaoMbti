// Package router 路由注册，集中管理所有 API 端点
package router

import (
	"net/http"

	"mini-app-backend/config"
	"mini-app-backend/controller"
	"mini-app-backend/middleware"

	"github.com/gin-gonic/gin"
)

// Setup 创建并配置 Gin 引擎，注册所有路由和中间件
func Setup() *gin.Engine {
	r := gin.Default()

	cfg := config.Load()

	// 全局 CORS 中间件
	r.Use(middleware.Cors())

	// ==================== API v1 路由组（新版本，推荐） ====================
	v1 := r.Group("/api/v1")
	{
		// 公开接口（无需鉴权）
		if cfg.AppEnv != "production" {
			v1.POST("/login", controller.UserLogin)
		}
		v1.POST("/wx-login", controller.HandleWxLogin) // 微信小程序静默登录
		v1.POST("/guest-login", middleware.RateLimit(5), controller.GuestLogin)
		v1.GET("/dashboard", controller.GetDashboard)
		v1.GET("/personality/labels", controller.GetLabels) // 人格图鉴元信息
		v1.GET("/personality/topics", controller.GetTopics) // 阿茶叔茶铺话题列表

		// AI 接口：可选鉴权（登录按用户配额，未登录按 IP 兜底）+ 每分钟限流防刷
		ai := v1.Group("")
		ai.Use(middleware.OptionalAuth(cfg.JWT.Secret))
		ai.Use(middleware.RateLimit(cfg.AI.RateLimitPerMin))
		{
			ai.POST("/chat", controller.HandleChat)
			ai.POST("/personality/chat", controller.HandlePersonalityChat) // 潮汕人格AI聊天
		}

		// 额度查询：可选鉴权，按同一身份返回今日剩余额度供前端展示（不占限流额度）
		quota := v1.Group("")
		quota.Use(middleware.OptionalAuth(cfg.JWT.Secret))
		{
			quota.GET("/quota", controller.GetQuota)
			quota.POST("/quota/degrade", controller.SetQuotaDegrade) // 手动切换省流（降级）模式
		}

		// 需 JWT 鉴权的接口
		auth := v1.Group("")
		auth.Use(middleware.Auth(cfg.JWT.Secret))
		{
			auth.GET("/user/info", controller.GetUserInfo)
			auth.PUT("/user/info", controller.UpdateUserInfo)
			auth.GET("/get_user", middleware.RequireNonGuest(), controller.GetUserList)
			auth.POST("/refresh-token", controller.RefreshToken)

			// 人格档案：测评结果持久化
			auth.POST("/assessment", controller.CreateAssessment)
			auth.GET("/assessment/list", controller.ListAssessments)

			// 人格合盘
			auth.POST("/relation", controller.CreateRelation)
			auth.GET("/relation/list", controller.ListRelations)
		}

		// 管理后台接口（需鉴权）
		admin := v1.Group("/admin")
		admin.Use(middleware.Auth(cfg.JWT.Secret), middleware.RequireNonGuest())
		{
			admin.GET("/status", controller.AdminStatus)
			admin.POST("/start", controller.AdminStart)
			admin.POST("/stop", controller.AdminStop)
			admin.POST("/restart", controller.AdminRestart)
			admin.POST("/reset-data", controller.AdminResetData)
			admin.GET("/logs", controller.AdminLogs)
		}

		// 接口定义管理（CRUD，需鉴权）
		apiDef := v1.Group("/api-definitions")
		apiDef.Use(middleware.Auth(cfg.JWT.Secret), middleware.RequireNonGuest())
		{
			apiDef.GET("", controller.ListApiDefinitions)
			apiDef.GET("/:id", controller.GetApiDefinition)
			apiDef.POST("", controller.CreateApiDefinition)
			apiDef.PUT("/:id", controller.UpdateApiDefinition)
			apiDef.DELETE("/:id", controller.DeleteApiDefinition)
			apiDef.POST("/:id/toggle", controller.ToggleApiDefinition)
		}
	}

	// ==================== 旧版 /api 路由组（301 重定向到 /api/v1） ====================
	legacy := r.Group("/api")
	{
		// 公开接口 → 301 重定向
		if cfg.AppEnv != "production" {
			legacy.POST("/login", redirectToV1("/api/v1/login"))
		}
		legacy.GET("/dashboard", redirectToV1("/api/v1/dashboard"))

		// 需鉴权的接口 → 301 重定向
		legacyAuth := legacy.Group("")
		legacyAuth.Use(middleware.Auth(cfg.JWT.Secret))
		{
			legacyAuth.GET("/user/info", redirectToV1("/api/v1/user/info"))
			legacyAuth.PUT("/user/info", redirectToV1("/api/v1/user/info"))
			legacyAuth.GET("/get_user", redirectToV1("/api/v1/get_user"))
		}

		// 管理后台接口 → 301 重定向
		legacyAdmin := legacy.Group("/admin")
		{
			legacyAdmin.GET("/status", redirectToV1("/api/v1/admin/status"))
			legacyAdmin.POST("/start", redirectToV1("/api/v1/admin/start"))
			legacyAdmin.POST("/stop", redirectToV1("/api/v1/admin/stop"))
			legacyAdmin.POST("/restart", redirectToV1("/api/v1/admin/restart"))
			legacyAdmin.POST("/reset-data", redirectToV1("/api/v1/admin/reset-data"))
			legacyAdmin.GET("/logs", redirectToV1("/api/v1/admin/logs"))
		}

		// 接口定义管理 → 301 重定向
		legacyApiDef := legacy.Group("/api-definitions")
		{
			legacyApiDef.GET("", redirectToV1("/api/v1/api-definitions"))
			legacyApiDef.GET("/:id", redirectToV1("/api/v1/api-definitions/:id"))
			legacyApiDef.POST("", redirectToV1("/api/v1/api-definitions"))
			legacyApiDef.PUT("/:id", redirectToV1("/api/v1/api-definitions/:id"))
			legacyApiDef.DELETE("/:id", redirectToV1("/api/v1/api-definitions/:id"))
			legacyApiDef.POST("/:id/toggle", redirectToV1("/api/v1/api-definitions/:id/toggle"))
		}
	}

	// 动态接口兜底：匹配数据库中注册的自定义接口（优先级最低）
	r.NoRoute(controller.DynamicApiHandler)

	return r
}

// redirectToV1 返回一个 Gin 处理器，对旧版 /api 路径返回 301 重定向到 /api/v1
func redirectToV1(targetPath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 构造完整的目标 URL
		scheme := "http"
		if c.Request.TLS != nil {
			scheme = "https"
		}
		host := c.Request.Host
		targetURL := scheme + "://" + host + targetPath

		// 保留查询参数
		if c.Request.URL.RawQuery != "" {
			targetURL += "?" + c.Request.URL.RawQuery
		}

		c.Redirect(http.StatusMovedPermanently, targetURL)
	}
}

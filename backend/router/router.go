// Package router 路由注册，集中管理所有 API 端点
package router

import (
	"net/http"

	"mini-app-backend/config"
	"mini-app-backend/controller"
	"mini-app-backend/middleware"
	"mini-app-backend/service"

	"github.com/gin-gonic/gin"
)

// Setup 创建并配置 Gin 引擎，注册所有路由和中间件
func Setup() *gin.Engine {
	r := gin.Default()

	cfg := config.Load()

	// 全局 CORS 中间件
	r.Use(middleware.Cors())

	// 本地媒体静态服务（冒烟阶段）：/media/<file> → 后端运行目录下 storage/media
	r.Static("/media", service.MediaDir)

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
		v1.GET("/personality/topics", controller.GetTopics) // 活头仔 话题列表
		v1.POST("/mbti/test", controller.ScoreMBTI)         // 潮汕人格测评计分（后端单一数据源）

		// AI 接口：可选鉴权（登录按用户配额，未登录按 IP 兜底）+ 每分钟限流防刷
		// 限流阈值实时读取可配置的额度策略，管理后台调整后即时生效
		ai := v1.Group("")
		ai.Use(middleware.OptionalAuth(cfg.JWT.Secret))
		ai.Use(middleware.RateLimitDynamic(func() int { return service.GetQuotaPolicy().RateLimitPerMin }))
		{
			ai.POST("/chat", controller.HandleChat)
			ai.POST("/personality/chat", controller.HandlePersonalityChat) // 潮汕人格AI聊天

			// 多模态（冒烟阶段）：上传 / 图片取字 / 语音转文字
			ai.POST("/media/upload", controller.UploadMedia)
			ai.POST("/media/ocr", controller.OCRMedia)
			ai.POST("/media/asr", controller.ASRMedia)
		}

		// 额度查询：可选鉴权，按同一身份返回今日剩余额度供前端展示（不占限流额度）
		quota := v1.Group("")
		quota.Use(middleware.OptionalAuth(cfg.JWT.Secret))
		{
			quota.GET("/quota", controller.GetQuota)
			quota.POST("/quota/degrade", controller.SetQuotaDegrade) // 手动切换省流（降级）模式
		}

		// 短信验证码登录 / 手机号绑定：可选鉴权（携带游客 Token 时绑定到该账号）
		sms := v1.Group("")
		sms.Use(middleware.OptionalAuth(cfg.JWT.Secret))
		{
			// 发码会计费，收紧到 3 次/分；登录校验不花钱，放宽到 10 次/分，避免用户输错即被限流
			sms.POST("/sms/send", middleware.RateLimit(3), controller.SendSmsCode)
			sms.POST("/sms/login", middleware.RateLimit(10), controller.SmsLogin)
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

		// 管理后台登录（公开 + 限流）
		v1.POST("/admin/login", middleware.RateLimit(5), controller.AdminLogin)

		// 管理后台（仅管理员身份）
		adminMgmt := v1.Group("/admin")
		adminMgmt.Use(middleware.Auth(cfg.JWT.Secret), middleware.RequireAdmin())
		{
			adminMgmt.GET("/me", controller.AdminMe)
			adminMgmt.GET("/dev-access", middleware.RequirePermission("dev:access"), controller.AdminDevAccess)
			adminMgmt.GET("/dashboard", middleware.RequirePermission("dashboard"), controller.AdminDashboard)

			adminMgmt.GET("/users", middleware.RequirePermission("user:read"), controller.ListAdminUsers)
			adminMgmt.GET("/users/:id", middleware.RequirePermission("user:read"), controller.GetAdminUser)

			adminMgmt.GET("/usage/summary", middleware.RequirePermission("usage:read"), controller.AdminUsageSummary)
			adminMgmt.GET("/usage/records", middleware.RequirePermission("usage:read"), controller.AdminUsageRecords)
			adminMgmt.GET("/usage/trend", middleware.RequirePermission("usage:read"), controller.AdminUsageTrend)

			// AI 观板：成本 / 性能指标（与「AI 用量」同一权限）
			adminMgmt.GET("/metrics/overview", middleware.RequirePermission("usage:read"), controller.AdminMetricsOverview)
			adminMgmt.GET("/metrics/trend", middleware.RequirePermission("usage:read"), controller.AdminMetricsTrend)
			adminMgmt.GET("/metrics/latency", middleware.RequirePermission("usage:read"), controller.AdminMetricsLatency)
			adminMgmt.GET("/metrics/cost-breakdown", middleware.RequirePermission("usage:read"), controller.AdminMetricsCostBreakdown)
			adminMgmt.GET("/metrics/calls", middleware.RequirePermission("usage:read"), controller.AdminMetricsCalls)
			adminMgmt.GET("/metrics/quality", middleware.RequirePermission("usage:read"), controller.AdminMetricsQuality)

			// AI 评测台：用例管理 + 跑批（规则全量 + 抽样 LLM 裁判）
			adminMgmt.GET("/eval/cases", middleware.RequirePermission("eval:manage"), controller.ListEvalCases)
			adminMgmt.POST("/eval/cases", middleware.RequirePermission("eval:manage"), controller.CreateEvalCase)
			adminMgmt.PUT("/eval/cases/:id", middleware.RequirePermission("eval:manage"), controller.UpdateEvalCase)
			adminMgmt.DELETE("/eval/cases/:id", middleware.RequirePermission("eval:manage"), controller.DeleteEvalCase)
			adminMgmt.POST("/eval/batches", middleware.RequirePermission("eval:manage"), controller.RunEvalBatch)
			adminMgmt.GET("/eval/batches", middleware.RequirePermission("eval:manage"), controller.ListEvalBatches)
			adminMgmt.GET("/eval/batches/:id", middleware.RequirePermission("eval:manage"), controller.GetEvalBatch)
			adminMgmt.GET("/eval/batches/:id/results", middleware.RequirePermission("eval:manage"), controller.ListEvalBatchResults)

			adminMgmt.GET("/permissions", middleware.RequirePermission("role:manage"), controller.ListPermissions)
			adminMgmt.GET("/roles", middleware.RequirePermission("role:manage"), controller.ListRoles)
			adminMgmt.POST("/roles", middleware.RequirePermission("role:manage"), controller.CreateRole)
			adminMgmt.PUT("/roles/:id", middleware.RequirePermission("role:manage"), controller.UpdateRole)
			adminMgmt.DELETE("/roles/:id", middleware.RequirePermission("role:manage"), controller.DeleteRole)

			adminMgmt.GET("/admins", middleware.RequirePermission("admin:manage"), controller.ListAdmins)
			adminMgmt.POST("/admins", middleware.RequirePermission("admin:manage"), controller.CreateAdmin)
			adminMgmt.PUT("/admins/:id", middleware.RequirePermission("admin:manage"), controller.UpdateAdmin)
			adminMgmt.PUT("/admins/:id/password", middleware.RequirePermission("admin:manage"), controller.ResetAdminPassword)
			adminMgmt.DELETE("/admins/:id", middleware.RequirePermission("admin:manage"), controller.DeleteAdmin)

			// 内容配置（提示词 / 人格标签 / 题库 / 话题）：写操作后即时生效
			adminMgmt.GET("/prompts", middleware.RequirePermission("content:manage"), controller.ListPromptBlocks)
			adminMgmt.PUT("/prompts/:id", middleware.RequirePermission("content:manage"), controller.UpdatePromptBlock)

			adminMgmt.GET("/personality-labels", middleware.RequirePermission("content:manage"), controller.ListPersonalityLabels)
			adminMgmt.POST("/personality-labels", middleware.RequirePermission("content:manage"), controller.CreatePersonalityLabel)
			adminMgmt.PUT("/personality-labels/:id", middleware.RequirePermission("content:manage"), controller.UpdatePersonalityLabel)
			adminMgmt.DELETE("/personality-labels/:id", middleware.RequirePermission("content:manage"), controller.DeletePersonalityLabel)

			adminMgmt.GET("/questions", middleware.RequirePermission("content:manage"), controller.ListQuestions)
			adminMgmt.POST("/questions", middleware.RequirePermission("content:manage"), controller.CreateQuestion)
			adminMgmt.PUT("/questions/:id", middleware.RequirePermission("content:manage"), controller.UpdateQuestion)
			adminMgmt.DELETE("/questions/:id", middleware.RequirePermission("content:manage"), controller.DeleteQuestion)

			adminMgmt.GET("/topics", middleware.RequirePermission("content:manage"), controller.ListTopics)
			adminMgmt.POST("/topics", middleware.RequirePermission("content:manage"), controller.CreateTopic)
			adminMgmt.PUT("/topics/:id", middleware.RequirePermission("content:manage"), controller.UpdateTopic)
			adminMgmt.DELETE("/topics/:id", middleware.RequirePermission("content:manage"), controller.DeleteTopic)

			// 接口管理（复用接口定义控制器，限管理员 + 权限）
			adminMgmt.GET("/api-definitions", middleware.RequirePermission("api:manage"), controller.ListApiDefinitions)
			adminMgmt.GET("/api-definitions/:id", middleware.RequirePermission("api:manage"), controller.GetApiDefinition)
			adminMgmt.POST("/api-definitions", middleware.RequirePermission("api:manage"), controller.CreateApiDefinition)
			adminMgmt.PUT("/api-definitions/:id", middleware.RequirePermission("api:manage"), controller.UpdateApiDefinition)
			adminMgmt.DELETE("/api-definitions/:id", middleware.RequirePermission("api:manage"), controller.DeleteApiDefinition)
			adminMgmt.POST("/api-definitions/:id/toggle", middleware.RequirePermission("api:manage"), controller.ToggleApiDefinition)

			// 测评 / 合盘记录
			adminMgmt.GET("/records/summary", middleware.RequirePermission("record:read"), controller.AdminRecordsSummary)
			adminMgmt.GET("/records/assessments", middleware.RequirePermission("record:read"), controller.ListAdminAssessments)
			adminMgmt.GET("/records/assessments/:id", middleware.RequirePermission("record:read"), controller.GetAdminAssessment)
			adminMgmt.GET("/records/relations", middleware.RequirePermission("record:read"), controller.ListAdminRelations)

			// 额度策略（可在线配置，保存后即时生效）
			adminMgmt.GET("/quota/policy", middleware.RequirePermission("quota:manage"), controller.GetAdminQuotaPolicy)
			adminMgmt.PUT("/quota/policy", middleware.RequirePermission("quota:manage"), controller.UpdateAdminQuotaPolicy)
			adminMgmt.GET("/quota/overview", middleware.RequirePermission("quota:manage"), controller.AdminQuotaOverview)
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

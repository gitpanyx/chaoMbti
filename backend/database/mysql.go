// Package database 数据库初始化与种子数据管理
package database

import (
	"fmt"
	"log"
	"os"
	"strings"

	"mini-app-backend/config"
	"mini-app-backend/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// DB 全局数据库连接实例
var DB *gorm.DB

// Init 初始化数据库连接、自动迁移并插入种子数据
func Init(cfg *config.Config) {
	var err error
	DB, err = gorm.Open(mysql.Open(cfg.Database.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	if err := prepareUserIdentitySchema(); err != nil {
		log.Fatalf("Failed to prepare user identity migration: %v", err)
	}

	// 自动迁移所有模型表结构
	if err := DB.AutoMigrate(
		&model.User{},
		&model.DashboardStat{},
		&model.ActivityLog{},
		&model.ApiDefinition{},
		&model.Assessment{}, // 潮汕人格测评记录
		&model.Relation{},   // 人格合盘记录
		&model.TokenUsage{}, // AI 每日用量与成本
		&model.Admin{},      // 后台管理员账号
		&model.Role{},       // 后台角色

		&model.PersonalityLabel{},   // 内容配置：人格标签
		&model.AssessmentQuestion{}, // 内容配置：测评题库
		&model.IPTopic{},            // 内容配置：话题
		&model.PromptBlock{},        // 内容配置：提示词片段
		&model.AICallLog{},          // 看板：AI 调用明细（成本 / 性能）
		&model.RecognitionCache{},   // 多模态识别结果缓存（OCR / 回复，节省 token）

		&model.EvalCase{},       // 评测：用例
		&model.EvalBatch{},      // 评测：跑批汇总
		&model.EvalCaseResult{}, // 评测：单用例结果

		&model.QuotaPolicy{}, // AI 额度策略（管理后台可配置）
	); err != nil {
		log.Fatalf("Failed to migrate: %v", err)
	}

	// 种子数据：仅当表为空时插入
	seedDashboardData()
	seedApiDefinitions()
	seedRole()
	seedAdmin()
	seedIPContent()
	seedQuotaPolicy()

	log.Println("Database connected & migrated successfully")
}

// prepareUserIdentitySchema makes existing identity columns nullable before
// AutoMigrate creates unique indexes for guest IDs and verified phone numbers.
func prepareUserIdentitySchema() error {
	if !DB.Migrator().HasTable(&model.User{}) {
		return nil
	}

	if DB.Migrator().HasColumn(&model.User{}, "phone") {
		var duplicatePhones int64
		err := DB.Raw("SELECT COUNT(*) FROM (SELECT phone FROM users WHERE phone IS NOT NULL AND phone <> '' GROUP BY phone HAVING COUNT(*) > 1) AS duplicate_phones").Scan(&duplicatePhones).Error
		if err != nil {
			return err
		}
		if duplicatePhones > 0 {
			return fmt.Errorf("found %d duplicate non-empty phone numbers; resolve them before adding the unique phone index", duplicatePhones)
		}

		if err := makeUserColumnNullable("phone", "varchar(20)"); err != nil {
			return err
		}
		if err := DB.Exec("UPDATE users SET phone = NULL WHERE phone = ''").Error; err != nil {
			return err
		}
	}

	if DB.Migrator().HasColumn(&model.User{}, "open_id") {
		if err := makeUserColumnNullable("open_id", "varchar(64)"); err != nil {
			return err
		}
	}
	return nil
}

func makeUserColumnNullable(name, definition string) error {
	columns, err := DB.Migrator().ColumnTypes(&model.User{})
	if err != nil {
		return err
	}
	for _, column := range columns {
		if !strings.EqualFold(column.Name(), name) {
			continue
		}
		if nullable, ok := column.Nullable(); ok && nullable {
			return nil
		}
		return DB.Exec(fmt.Sprintf("ALTER TABLE `users` MODIFY COLUMN `%s` %s NULL", name, definition)).Error
	}
	return fmt.Errorf("users.%s column not found", name)
}

// seedDashboardData 插入仪表盘默认统计数据和活动日志（仅当表为空）
func seedDashboardData() {
	var count int64
	DB.Model(&model.DashboardStat{}).Count(&count)
	if count == 0 {
		// 插入默认统计项
		stats := []model.DashboardStat{
			{StatKey: "today_visits", StatValue: "1286"},
			{StatKey: "total_orders", StatValue: "5942"},
			{StatKey: "revenue", StatValue: "218950.50"},
		}
		DB.Create(&stats)

		// 插入最近活动日志
		activities := []model.ActivityLog{
			{Title: "用户 admin 完成了订单 #5942"},
			{Title: "新用户 zhangsan 注册成功"},
			{Title: "系统定时任务：数据备份完成"},
			{Title: "用户 lisi 提交了退款申请"},
			{Title: "管理员更新了系统配置"},
		}
		DB.Create(&activities)
		log.Println("Dashboard seed data inserted")
	}
}

// seedApiDefinitions 插入预设的接口定义文档（仅当表为空）
func seedApiDefinitions() {
	var count int64
	DB.Model(&model.ApiDefinition{}).Count(&count)
	if count > 0 {
		return
	}

	defs := []model.ApiDefinition{
		{
			Name:            "用户登录",
			Method:          "POST",
			Path:            "/api/login",
			Description:     "模拟微信登录，获取JWT Token",
			NeedAuth:        false,
			Category:        "用户",
			RequestParams:   `[{"name":"code","type":"string","required":true,"desc":"微信登录凭证，模拟模式可传任意非空字符串"}]`,
			ResponseExample: `{"code":0,"msg":"ok","data":{"token":"eyJhbGciOi..."}}`,
			ResponseFields:  `[{"name":"data.token","type":"string","desc":"JWT Token，后续请求需携带"}]`,
			ErrorResponses:  `[{"code":400,"msg":"invalid params","cause":"code字段缺失"}]`,
			Enabled:         true,
		},
		{
			Name:            "获取用户信息",
			Method:          "GET",
			Path:            "/api/user/info",
			Description:     "获取当前登录用户的详细信息",
			NeedAuth:        true,
			Category:        "用户",
			RequestParams:   `[]`,
			ResponseExample: `{"code":0,"msg":"ok","data":{"id":1,"open_id":"oxxx","nickname":"测试用户","avatar":"","phone":"13800000000","created_at":"2026-06-03T12:00:00Z","updated_at":"2026-06-03T12:00:00Z"}}`,
			ResponseFields:  `[{"name":"data.id","type":"int","desc":"用户ID"},{"name":"data.nickname","type":"string","desc":"昵称"},{"name":"data.phone","type":"string","desc":"手机号"}]`,
			ErrorResponses:  `[{"code":401,"msg":"unauthorized","cause":"Token无效或过期"},{"code":404,"msg":"user not found","cause":"用户不存在"}]`,
			Enabled:         true,
		},
		{
			Name:            "更新用户信息",
			Method:          "PUT",
			Path:            "/api/user/info",
			Description:     "修改当前用户的昵称、头像、手机号",
			NeedAuth:        true,
			Category:        "用户",
			RequestParams:   `[{"name":"nickname","type":"string","required":false,"desc":"昵称"},{"name":"avatar","type":"string","required":false,"desc":"头像URL"},{"name":"phone","type":"string","required":false,"desc":"手机号"}]`,
			ResponseExample: `{"code":0,"msg":"ok"}`,
			ResponseFields:  `[]`,
			ErrorResponses:  `[{"code":400,"msg":"invalid params","cause":"请求参数格式错误"},{"code":500,"msg":"update failed","cause":"数据库更新失败"}]`,
			Enabled:         true,
		},
		{
			Name:            "仪表盘数据",
			Method:          "GET",
			Path:            "/api/dashboard",
			Description:     "获取首页仪表盘统计数据与最近活动",
			NeedAuth:        false,
			Category:        "数据",
			RequestParams:   `[]`,
			ResponseExample: `{"code":0,"msg":"ok","data":{"stats":{"today_visits":"1286","total_users":1,"total_orders":"5942","revenue":"218950.50"},"activities":[{"title":"用户admin完成订单","time":"06-03 20:07"}]}}`,
			ResponseFields:  `[{"name":"data.stats.today_visits","type":"string","desc":"今日访问量"},{"name":"data.stats.total_users","type":"int","desc":"总用户数"},{"name":"data.activities","type":"array","desc":"最近活动列表"}]`,
			ErrorResponses:  `[]`,
			BusinessLogic: `// 仪表盘业务逻辑：实时统计仪表盘数据
var stats = {
    today_visits: 1286,
    total_users: 1,
    total_orders: 5942,
    revenue: 218950.50
};

var activities = [
    { title: "用户 admin 完成了订单 #5942", time: "06-03 20:07" },
    { title: "新用户 zhangsan 注册成功", time: "06-03 19:45" },
    { title: "系统定时任务：数据备份完成", time: "06-03 18:00" },
    { title: "用户 lisi 提交了退款申请", time: "06-03 17:30" },
    { title: "管理员更新了系统配置", time: "06-03 16:15" }
];

// 支持 query 参数过滤：?type=stats 只返回统计，?type=activities 只返回活动
var type = request.query.type || "";
if (type === "stats") {
    response.data = { stats: stats };
} else if (type === "activities") {
    response.data = { activities: activities };
} else {
    response.data = { stats: stats, activities: activities };
}
response.code = 0;
response.msg = "ok";`,
			Enabled: true,
		},
		{
			Name:            "管理后台状态",
			Method:          "GET",
			Path:            "/api/admin/status",
			Description:     "返回后端运行状态和数据库连接信息",
			NeedAuth:        false,
			Category:        "管理",
			RequestParams:   `[]`,
			ResponseExample: `{"code":0,"msg":"ok","data":{"backend":{"status":"running","pid":22112},"database":{"connected":true,"user_count":1}}}`,
			ResponseFields:  `[{"name":"data.backend.status","type":"string","desc":"后端状态"},{"name":"data.database.connected","type":"bool","desc":"数据库是否连接"}]`,
			ErrorResponses:  `[]`,
			Enabled:         true,
		},
	}

	DB.Create(&defs)
	log.Println("API definitions seed data inserted")
}

// seedAdmin 首次启动时按环境变量创建一个默认管理员（仅当 admins 表为空）
func seedAdmin() {
	var count int64
	DB.Model(&model.Admin{}).Count(&count)
	if count > 0 {
		return
	}

	username := os.Getenv("ADMIN_USERNAME")
	password := os.Getenv("ADMIN_PASSWORD")
	if username == "" || password == "" {
		log.Println("未设置 ADMIN_USERNAME / ADMIN_PASSWORD，跳过管理员种子创建")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		log.Printf("管理员密码哈希失败: %v", err)
		return
	}
	if err := DB.Create(&model.Admin{Username: username, PasswordHash: string(hash), Nickname: "超级管理员", RoleKey: "super", Status: 1}).Error; err != nil {
		log.Printf("管理员种子创建失败: %v", err)
		return
	}
	log.Printf("已创建默认管理员: %s", username)
}

// seedRole 创建内置角色，并确保至少存在一个 super 管理员
func seedRole() {
	builtin := []model.Role{
		{Key: "super", Name: "超级管理员", Permissions: "[]", Builtin: true},
		{Key: "ops", Name: "运营", Permissions: `["dashboard","user:read","user:write","usage:read","content:manage","eval:manage"]`, Builtin: true},
		{Key: "viewer", Name: "只读", Permissions: `["dashboard","user:read","usage:read"]`, Builtin: true},
	}
	for i := range builtin {
		var cnt int64
		DB.Model(&model.Role{}).Where("`key` = ?", builtin[i].Key).Count(&cnt)
		if cnt == 0 {
			DB.Create(&builtin[i])
		}
	}

	// 确保至少有一个 super 管理员：若一个都没有，把最早的管理员提升为 super
	var superCnt int64
	DB.Model(&model.Admin{}).Where("role_key = ?", "super").Count(&superCnt)
	if superCnt == 0 {
		var first model.Admin
		if err := DB.Order("id ASC").First(&first).Error; err == nil {
			DB.Model(&first).Update("role_key", "super")
			log.Printf("已将管理员 %s 提升为超级管理员", first.Username)
		}
	}
}

// seedIPContent 初始化内容配置（人格标签 / 测评题目 / 话题 / 提示词片段），仅当对应表为空
func seedIPContent() {
	// 人格标签
	var labelCnt int64
	DB.Model(&model.PersonalityLabel{}).Count(&labelCnt)
	if labelCnt == 0 {
		labels := make([]model.PersonalityLabel, 0, len(config.LabelOrder))
		for i, key := range config.LabelOrder {
			info, ok := config.AllPersonalityLabels[key]
			if !ok {
				continue
			}
			labels = append(labels, model.PersonalityLabel{
				LabelKey:    info.Key,
				Name:        info.Name,
				Description: info.Desc,
				Scene:       info.Scene,
				Traits:      info.Traits,
				Advice:      info.Advice,
				Sort:        i,
			})
		}
		if len(labels) > 0 {
			DB.Create(&labels)
		}
	}

	// 测评题库
	var qCnt int64
	DB.Model(&model.AssessmentQuestion{}).Count(&qCnt)
	if qCnt == 0 {
		seeds := config.DefaultQuestions()
		qs := make([]model.AssessmentQuestion, 0, len(seeds))
		for _, s := range seeds {
			qs = append(qs, model.AssessmentQuestion{Seq: s.Seq, Question: s.Question, OptionA: s.OptionA, OptionB: s.OptionB, OptionC: s.OptionC})
		}
		if len(qs) > 0 {
			DB.Create(&qs)
		}
	}

	// 话题
	var topicCnt int64
	DB.Model(&model.IPTopic{}).Count(&topicCnt)
	if topicCnt == 0 {
		topics := make([]model.IPTopic, 0, len(config.IP().Topics))
		for i, t := range config.IP().Topics {
			topics = append(topics, model.IPTopic{
				TopicKey:    t.Key,
				Name:        t.Name,
				Description: t.Desc,
				Intro:       t.Intro,
				Placeholder: t.Placeholder,
				Greeting:    t.Greeting,
				Sort:        i,
			})
		}
		if len(topics) > 0 {
			DB.Create(&topics)
		}
	}

	// 提示词片段
	var blockCnt int64
	DB.Model(&model.PromptBlock{}).Count(&blockCnt)
	if blockCnt == 0 {
		blocks := make([]model.PromptBlock, 0)
		for _, b := range config.DefaultPromptBlocks() {
			blocks = append(blocks, model.PromptBlock{BlockKey: b.Key, Name: b.Name, Description: b.Description, Content: b.Content})
		}
		if len(blocks) > 0 {
			DB.Create(&blocks)
		}
	}
}

// seedQuotaPolicy 初始化 AI 额度策略（单行 ID=1），仅当表为空时以环境变量默认值写入
func seedQuotaPolicy() {
	var cnt int64
	DB.Model(&model.QuotaPolicy{}).Count(&cnt)
	if cnt > 0 {
		return
	}
	ai := config.Load().AI
	DB.Create(&model.QuotaPolicy{
		ID:                1,
		DailyBudgetYuan:   ai.DailyBudgetYuan,
		DegradeRatio:      ai.DegradeRatio,
		DegradedMaxTokens: ai.DegradedMaxTokens,
		DegradeModel:      ai.DegradeModel,
		RateLimitPerMin:   ai.RateLimitPerMin,
	})
	log.Println("Quota policy seed data inserted")
}

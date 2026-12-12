# 潮汕人格 AI 深度解读 — 变更记录

## 变更日期
2026-06-07

## 新增文件

### backend/config/prompts.go
System Prompt 构建器。包含：
- 10 种人格标签完整信息（Key/Name/Desc/Scene/Traits/Advice）
- 15 道题的原文与选项
- 潮汕文化背景知识（三市差异、工夫茶、饮食、俗语、生活场景、精神内涵）
- `BuildPersonalitySystemPrompt()` 主函数

### backend/controller/personality.go
`POST /api/v1/personality/chat` 控制器。
- 接收 label、answers、scores、messages
- 构建 System Prompt 后调用 DeepSeek V4 Pro
- 支持流式/非流式两种模式

## 修改文件

### backend/router/router.go
第 31 行新增路由：
`v1.POST("/personality/chat", controller.HandlePersonalityChat)`

### frontend/src/pages/mbti/mbti.vue
结果页新增：
- 入口按钮：「和 AI 聊聊你的性格」
- 半屏聊天面板（暗色主题"阿茶叔的茶铺"）
- 聊天逻辑：`sendChatMsg()` 调 `/api/v1/personality/chat`

// Package model 数据库模型定义
package model

import (
	"time"
)

// ApiDefinition 接口定义模型，描述一个 API 端点的完整元数据
// 支持文档化呈现请求参数、响应格式和错误码
type ApiDefinition struct {
	ID              uint      `gorm:"primarykey" json:"id"`
	Name            string    `gorm:"size:128;not null" json:"name"`                              // 接口名称
	Method          string    `gorm:"size:10;uniqueIndex:idx_method_path;not null" json:"method"` // HTTP 方法（GET/POST/PUT/DELETE）
	Path            string    `gorm:"size:256;uniqueIndex:idx_method_path;not null" json:"path"`  // 接口路径（method+path 联合唯一）
	Description     string    `gorm:"size:512" json:"description"`                                // 接口功能描述
	NeedAuth        bool      `gorm:"default:false" json:"need_auth"`                             // 是否需要鉴权
	Category        string    `gorm:"size:64;default:'general'" json:"category"`                  // 接口分类（用于前端分组展示）
	RequestParams   string    `gorm:"type:text" json:"request_params"`                            // 请求参数 JSON 描述
	ResponseExample string    `gorm:"type:text" json:"response_example"`                          // 响应示例 JSON
	ResponseFields  string    `gorm:"type:text" json:"response_fields"`                           // 响应字段说明 JSON
	ErrorResponses  string    `gorm:"type:text" json:"error_responses"`                           // 错误码说明 JSON
	BusinessLogic   string    `gorm:"type:text" json:"business_logic"`                            // 业务逻辑 JS 代码（goja 执行）
	Enabled         bool      `gorm:"default:true" json:"enabled"`                                // 是否启用（禁用后动态路由不会匹配）
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

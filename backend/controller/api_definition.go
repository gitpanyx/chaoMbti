// Package controller 接口定义管理控制器，提供接口的 CRUD 和动态路由功能
package controller

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"mini-app-backend/database"
	"mini-app-backend/model"

	"github.com/dop251/goja"
	"github.com/gin-gonic/gin"
)

// ListApiDefinitions 获取所有接口定义列表，按分类和 ID 排序
func ListApiDefinitions(c *gin.Context) {
	var defs []model.ApiDefinition
	database.DB.Order("category, id").Find(&defs)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": defs})
}

// GetApiDefinition 根据 ID 获取单个接口定义的完整信息
func GetApiDefinition(c *gin.Context) {
	id := c.Param("id")
	var def model.ApiDefinition
	if err := database.DB.First(&def, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "接口不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": def})
}

// CreateApiDefinition 新建接口定义，自动规范化路径并设置默认启用状态
func CreateApiDefinition(c *gin.Context) {
	var def model.ApiDefinition
	if err := c.ShouldBindJSON(&def); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误: " + err.Error()})
		return
	}

	// 确保路径以 "/" 开头
	if !strings.HasPrefix(def.Path, "/") {
		def.Path = "/" + def.Path
	}
	def.Enabled = true

	if err := database.DB.Create(&def).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"code": 409, "msg": "创建失败，路径可能已存在: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "创建成功", "data": def})
}

// UpdateApiDefinition 更新接口定义的允许字段，支持部分更新
func UpdateApiDefinition(c *gin.Context) {
	id := c.Param("id")
	var def model.ApiDefinition
	if err := database.DB.First(&def, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "接口不存在"})
		return
	}

	// 解析请求体为 map，方便部分更新
	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}

	// 仅允许更新白名单内的字段，防止越权修改
	allowedFields := []string{
		"name", "method", "path", "description", "need_auth", "category",
		"request_params", "response_example", "response_fields", "error_responses",
		"business_logic",
	}

	updates := map[string]interface{}{}
	for _, field := range allowedFields {
		if val, ok := input[field]; ok {
			if field == "path" {
				// 规范化路径
				s := val.(string)
				if !strings.HasPrefix(s, "/") {
					s = "/" + s
				}
				updates[field] = s
			} else {
				updates[field] = val
			}
		}
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "无有效更新字段"})
		return
	}

	if err := database.DB.Model(&def).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "更新失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "更新成功"})
}

// DeleteApiDefinition 根据 ID 删除接口定义
func DeleteApiDefinition(c *gin.Context) {
	id := c.Param("id")
	if err := database.DB.Delete(&model.ApiDefinition{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "删除成功"})
}

// ToggleApiDefinition 切换接口的启用/禁用状态
func ToggleApiDefinition(c *gin.Context) {
	id := c.Param("id")
	var def model.ApiDefinition
	if err := database.DB.First(&def, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "接口不存在"})
		return
	}

	// 翻转启用状态
	def.Enabled = !def.Enabled
	database.DB.Save(&def)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": def})
}

// DynamicApiHandler 动态接口兜底处理器
// 匹配数据库中已注册且启用（enabled）的接口定义：
//   - 如果有 business_logic，使用 goja 执行 JS 代码并返回结果
//   - 否则返回预配置的 response_example 或默认响应
func DynamicApiHandler(c *gin.Context) {
	method := c.Request.Method
	path := c.Request.URL.Path

	// 查找匹配的启用接口定义
	var def model.ApiDefinition
	if err := database.DB.Where("method = ? AND path = ? AND enabled = ?", method, path, true).First(&def).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "endpoint not found"})
		return
	}

	// 如果定义了业务逻辑 JS，使用 goja 执行
	if def.BusinessLogic != "" {
		executeBusinessLogic(c, &def)
		return
	}

	// 无业务逻辑：解析预定义的响应示例 JSON，失败则返回默认响应
	var resp map[string]interface{}
	if def.ResponseExample != "" {
		json.Unmarshal([]byte(def.ResponseExample), &resp)
	}
	if resp == nil {
		resp = map[string]interface{}{"code": 0, "msg": "ok", "data": def.Name + " works!"}
	}
	c.JSON(http.StatusOK, resp)
}

// executeBusinessLogic 使用 goja JS 运行时执行业务逻辑代码
// 注入 request 对象（method / path / query / body / headers）和 response 对象（code / msg / data）
func executeBusinessLogic(c *gin.Context, def *model.ApiDefinition) {
	vm := goja.New()

	// === 构建 request 对象 ===
	// query 参数
	queryObj := vm.NewObject()
	for key, vals := range c.Request.URL.Query() {
		if len(vals) > 0 {
			queryObj.Set(key, vals[0])
		}
	}

	// headers
	headersObj := vm.NewObject()
	for key, vals := range c.Request.Header {
		if len(vals) > 0 {
			headersObj.Set(key, vals[0])
		}
	}

	// body（GET/HEAD 请求 body 为 null）
	var bodyVal goja.Value
	if c.Request.Method != "GET" && c.Request.Method != "HEAD" && c.Request.Body != nil {
		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err == nil && len(bodyBytes) > 0 {
			var bodyMap map[string]interface{}
			if json.Unmarshal(bodyBytes, &bodyMap) == nil {
				bodyVal = vm.ToValue(bodyMap)
			} else {
				bodyVal = vm.ToValue(string(bodyBytes))
			}
		}
	}
	if bodyVal == nil {
		bodyVal = goja.Null()
	}

	requestObj := vm.NewObject()
	requestObj.Set("method", c.Request.Method)
	requestObj.Set("path", c.Request.URL.Path)
	requestObj.Set("query", queryObj)
	requestObj.Set("body", bodyVal)
	requestObj.Set("headers", headersObj)
	vm.Set("request", requestObj)

	// === 注入 response 对象（默认值） ===
	responseObj := vm.NewObject()
	responseObj.Set("code", int64(0))
	responseObj.Set("msg", "ok")
	responseObj.Set("data", goja.Null())
	vm.Set("response", responseObj)

	// === 注入 console.log 用于调试 ===
	consoleObj := vm.NewObject()
	consoleObj.Set("log", func(call goja.FunctionCall) goja.Value {
		args := make([]interface{}, len(call.Arguments))
		for i, arg := range call.Arguments {
			args[i] = arg.Export()
		}
		fmt.Fprintf(gin.DefaultWriter, "[JS Console] %v\n", args)
		return goja.Undefined()
	})
	vm.Set("console", consoleObj)

	// === 注入 db 对象，提供数据库查询能力 ===
	dbObj := vm.NewObject()
	dbObj.Set("query", func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) < 1 {
			panic(vm.ToValue("db.query(sql) requires a SQL string argument"))
		}
		sql := call.Arguments[0].String()
		// 使用 GORM 原始 SQL 查询，结果扫描为 []map[string]interface{}
		var results []map[string]interface{}
		if err := database.DB.Raw(sql).Scan(&results).Error; err != nil {
			panic(vm.ToValue(fmt.Sprintf("SQL error: %v", err)))
		}
		// 如果 Scan 返回 nil（非查询语句），返回空数组
		if results == nil {
			results = []map[string]interface{}{}
		}
		return vm.ToValue(results)
	})
	vm.Set("db", dbObj)

	// === 执行 JS 代码 ===
	_, err := vm.RunString(def.BusinessLogic)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  500,
			"msg":   "JS execution error",
			"error": err.Error(),
		})
		return
	}

	// === 提取 response 对象的值 ===
	respCode := responseObj.Get("code").Export()
	respMsg := responseObj.Get("msg").Export()
	respData := responseObj.Get("data").Export()

	code := int64(0)
	if v, ok := respCode.(int64); ok {
		code = v
	} else if v, ok := respCode.(float64); ok {
		code = int64(v)
	}

	msg := "ok"
	if v, ok := respMsg.(string); ok {
		msg = v
	}

	c.JSON(http.StatusOK, gin.H{
		"code": code,
		"msg":  msg,
		"data": respData,
	})
}

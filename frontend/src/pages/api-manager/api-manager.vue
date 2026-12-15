<!--
  api-manager.vue - 接口管理页面
  负责：接口定义的 CRUD / 启用禁用切换 / 分类筛选 / 请求/响应/错误码详情配置
-->
<template>
  <view class="container">
    <!-- 顶部操作栏：搜索 + 新建按钮 -->
    <view class="toolbar">
      <view class="search-box">
        <input v-model="search" placeholder="搜索接口名称或路径" class="search-input" @input="onSearch" />
      </view>
      <button class="btn-new" @tap="showForm()">+ 新建接口</button>
    </view>

    <!-- 分类筛选标签 -->
    <scroll-view scroll-x class="category-tabs" v-if="categories.length > 0">
      <view class="tabs-inner">
        <view
          v-for="cat in categories"
          :key="cat"
          :class="['tab', { active: selectedCategory === cat }]"
          @tap="filterByCategory(cat)"
        >
          {{ cat }}
        </view>
      </view>
    </scroll-view>

    <!-- 接口定义列表 -->
    <view v-if="filteredDefinitions.length > 0" class="list">
      <view
        v-for="def in filteredDefinitions"
        :key="def.id"
        :class="['api-item', { disabled: !def.enabled }]"
      >
        <!-- 接口头部：方法标签 + 名称 + 路径 -->
        <view class="api-head">
          <view class="api-head-left">
            <text :class="['method-tag', methodClass(def.method)]">{{ def.method }}</text>
            <text class="api-name">{{ def.name }}</text>
          </view>
          <view class="api-head-right">
            <!-- 启用/禁用开关 -->
            <switch
              :checked="def.enabled"
              @change="toggle(def)"
              color="#667eea"
              class="toggle"
            />
          </view>
        </view>
        <text class="api-path">{{ def.path }}</text>
        <text class="api-desc" v-if="def.description">{{ def.description }}</text>

        <!-- 操作按钮：查看详情、测试调用、编辑、删除 -->
        <view class="api-actions">
          <button size="mini" class="btn-detail" @tap="toggleDetail(def)">
            {{ expandedId === def.id ? '收起' : '详情' }}
          </button>
          <button size="mini" class="btn-test" :disabled="testLoading[def.id]" @tap="testApi(def)">
            {{ testLoading[def.id] ? '请求中...' : '测试' }}
          </button>
          <button size="mini" class="btn-edit" @tap="showForm(def)">编辑</button>
          <button size="mini" class="btn-delete" @tap="confirmDelete(def)">删除</button>
        </view>

        <!-- ====== 测试结果面板 ====== -->
        <view v-if="testResults[def.id]" class="test-panel">
          <view class="test-header">
            <text class="test-title">测试结果</text>
            <text :class="['test-status', testResults[def.id].ok ? 'status-ok' : 'status-fail']">
              {{ testResults[def.id].statusCode }} {{ testResults[def.id].ok ? 'OK' : 'FAIL' }}
            </text>
            <button size="mini" class="btn-close-test" @tap="closeTest(def.id)">关闭</button>
          </view>
          <view class="code-block">{{ formattedTestResult(testResults[def.id]) }}</view>
        </view>

        <!-- ====== 详情展开区（请求参数/响应示例/字段/错误码） ====== -->
        <view v-if="expandedId === def.id" class="detail-panel">
          <!-- 请求参数 -->
          <view class="detail-section" v-if="parsedParams(def.request_params).length > 0">
            <text class="detail-title">请求参数</text>
            <view v-for="(p, i) in parsedParams(def.request_params)" :key="i" class="param-row">
              <text class="param-name">{{ p.name }}</text>
              <text class="param-type">{{ p.type }}</text>
              <text v-if="p.required" class="param-required">必填</text>
              <text class="param-desc">{{ p.desc }}</text>
            </view>
          </view>
          <!-- 响应示例 -->
          <view class="detail-section" v-if="def.response_example">
            <text class="detail-title">响应示例</text>
            <view class="code-block">{{ formattedJson(def.response_example) }}</view>
          </view>
          <!-- 响应字段 -->
          <view class="detail-section" v-if="parsedFields(def.response_fields).length">
            <text class="detail-title">响应字段</text>
            <view v-for="(f, i) in parsedFields(def.response_fields)" :key="i" class="param-row">
              <text class="param-name">{{ f.name }}</text>
              <text class="param-type">{{ f.type }}</text>
              <text class="param-desc">{{ f.desc }}</text>
            </view>
          </view>
          <!-- 错误响应 -->
          <view class="detail-section" v-if="parsedErrors(def.error_responses).length">
            <text class="detail-title">错误码说明</text>
            <view v-for="(e, i) in parsedErrors(def.error_responses)" :key="i" class="param-row">
              <text class="error-code">{{ e.code }}</text>
              <text class="error-msg">{{ e.msg }}</text>
              <text v-if="e.cause" class="error-cause">原因: {{ e.cause }}</text>
            </view>
          </view>
          <!-- 业务逻辑 -->
          <view class="detail-section" v-if="def.business_logic">
            <text class="detail-title">业务逻辑 (JavaScript)</text>
            <view class="code-block">{{ def.business_logic }}</view>
          </view>
        </view>
      </view>
    </view>

    <!-- 空状态占位 -->
    <view v-else class="empty-state">
      <text v-if="search">未找到匹配的接口</text>
      <text v-else>暂无接口定义，点击上方按钮新建</text>
    </view>

    <!-- ==================== 编辑/新建弹窗 ==================== -->
    <view v-if="showModal" class="modal-mask" @tap="closeModal">
      <view class="modal-card" @tap.stop="">
        <text class="modal-title">{{ editing ? '编辑接口' : '新建接口' }}</text>

        <!-- 基本字段 -->
        <view class="form-group">
          <text class="form-label">接口名称 *</text>
          <input v-model="form.name" placeholder="例如：用户登录" class="form-input" />
        </view>
        <view class="form-group">
          <text class="form-label">请求方法 *</text>
          <radio-group @change="e => form.method = e.detail.value">
            <label class="radio-label" v-for="m in ['GET','POST','PUT','DELETE']" :key="m">
              <radio :value="m" :checked="form.method === m" />{{ m }}
            </label>
          </radio-group>
        </view>
        <view class="form-group">
          <text class="form-label">接口路径 *</text>
          <input v-model="form.path" placeholder="例如：/api/login" class="form-input" />
        </view>
        <view class="form-group">
          <text class="form-label">功能描述</text>
          <textarea v-model="form.description" placeholder="简要描述接口功能" class="form-textarea" />
        </view>
        <view class="form-group">
          <text class="form-label">分类</text>
          <input v-model="form.category" placeholder="例如：用户 / 数据 / 管理" class="form-input" />
        </view>
        <view class="form-group">
          <text class="form-label">需要鉴权</text>
          <switch :checked="form.need_auth" @change="e => form.need_auth = e.detail.value" color="#667eea" />
        </view>

        <!-- 请求参数编辑器 -->
        <view class="form-group">
          <text class="form-label">请求参数 (JSON 数组)</text>
          <textarea
            v-model="form.request_params"
            :placeholder="jsonHints.request_params"
            class="form-textarea code-area"
          />
        </view>
        <!-- 响应示例编辑器 -->
        <view class="form-group">
          <text class="form-label">响应示例 (JSON 对象)</text>
          <textarea
            v-model="form.response_example"
            :placeholder="jsonHints.response_example"
            class="form-textarea code-area"
          />
        </view>
        <!-- 响应字段编辑器 -->
        <view class="form-group">
          <text class="form-label">响应字段说明 (JSON 数组)</text>
          <textarea
            v-model="form.response_fields"
            :placeholder="jsonHints.response_fields"
            class="form-textarea code-area"
          />
        </view>
        <!-- 错误码编辑器 -->
        <view class="form-group">
          <text class="form-label">错误码说明 (JSON 数组)</text>
          <textarea
            v-model="form.error_responses"
            :placeholder="jsonHints.error_responses"
            class="form-textarea code-area"
          />
        </view>

        <!-- 业务逻辑编辑器 -->
        <view class="form-group">
          <text class="form-label">业务逻辑 (JavaScript，通过 request/response 对象交互)</text>
          <textarea
            v-model="form.business_logic"
            placeholder="// 通过 request 读取入参，通过 response 返回结果（示例见上方标签提示）"
            class="form-textarea logic-area"
          />
        </view>

        <!-- 弹窗操作按钮 -->
        <view class="modal-actions">
          <button class="btn-cancel" @tap="closeModal">取消</button>
          <button class="btn-submit" @tap="submitForm">{{ editing ? '保存' : '创建' }}</button>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { BASE_URL, request } from '@/utils/request.js'
import { guardDevPage } from '@/utils/adminGuard.js'

/** JSON 编辑器 placeholder 提示文本（避免 WXML 引号冲突，使用 Mustache 绑定） */
const jsonHints = {
  request_params: '[{"name":"id","type":"int","required":true,"desc":"用户ID"}]',
  response_example: '{"code":0,"msg":"ok","data":[]}',
  response_fields: '[{"name":"data.id","type":"int","desc":"用户ID"}]',
  error_responses: '[{"code":400,"msg":"参数错误","cause":"..."}]',
}

// ==================== 搜索 & 分类 ====================

/** 搜索关键词 */
const search = ref('')
/** 已选分类（空字符串 = 全部） */
const selectedCategory = ref('')
/** 从接口数据中提取的所有分类列表 */
const categories = ref([])
/** 当前展开详情的接口 ID（null = 无展开项） */
const expandedId = ref(null)

// ==================== 接口列表 ====================

/** 从后端获取的所有接口定义 */
const definitions = ref([])

/** 测试加载状态：key = 接口 ID，value = 是否请求中 */
const testLoading = ref({})

/** 测试结果缓存：key = 接口 ID，value = { ok, statusCode, data, error } */
const testResults = ref({})

/** 筛选后的接口定义（结合搜索词 + 分类） */
const filteredDefinitions = computed(() => {
  let list = definitions.value

  // 按分类筛选
  if (selectedCategory.value) {
    list = list.filter(d => d.category === selectedCategory.value)
  }

  // 按搜索词模糊匹配（名称或路径）
  if (search.value.trim()) {
    const keyword = search.value.trim().toLowerCase()
    list = list.filter(d =>
      d.name.toLowerCase().includes(keyword) ||
      d.path.toLowerCase().includes(keyword) ||
      (d.description && d.description.toLowerCase().includes(keyword))
    )
  }

  return list
})

// ==================== 表单弹窗 ====================

/** 是否显示表单弹窗 */
const showModal = ref(false)
/** 当前是否处于编辑模式（false = 新建模式） */
const editing = ref(false)
/** 编辑模式下的目标接口 ID */
const editingId = ref(null)
/** 表单数据绑定对象 */
const form = ref({
  name: '',
  method: 'GET',
  path: '',
  description: '',
  category: '',
  need_auth: false,
  request_params: '[]',
  response_example: '{}',
  response_fields: '[]',
  error_responses: '[]',
  business_logic: ''
})

// ==================== API 工具函数 ====================

// ==================== 数据加载 ====================

/** 从后端 /api/api-definitions 拉取全量接口定义 */
const loadDefinitions = async () => {
  const result = await request('/api/v1/api-definitions', 'GET')
  if (result.ok && result.data && result.data.code === 0) {
    definitions.value = result.data.data || []

    // 从接口数据中提取所有分类
    const catSet = new Set()
    definitions.value.forEach(d => {
      if (d.category) catSet.add(d.category)
    })
    categories.value = Array.from(catSet)
  } else {
    uni.showToast({ title: '加载接口定义失败', icon: 'none' })
  }
}

/** 按分类筛选 */
const filterByCategory = (cat) => {
  // 点击已选中分类时取消筛选
  selectedCategory.value = selectedCategory.value === cat ? '' : cat
  expandedId.value = null
}

/** 搜索输入处理（防抖由 computed 自行处理，这里仅做展开重置） */
const onSearch = () => {
  expandedId.value = null
}

// ==================== 详情展开/收起 ====================

/** 切换接口详情展开状态 */
const toggleDetail = (def) => {
  expandedId.value = expandedId.value === def.id ? null : def.id
}

// ==================== 表单操作 ====================

/** 显示表单弹窗（新建 / 编辑） */
const showForm = (def) => {
  if (def) {
    // 编辑模式：回填已有数据
    editing.value = true
    editingId.value = def.id
    form.value = {
      name: def.name,
      method: def.method,
      path: def.path,
      description: def.description || '',
      category: def.category || '',
      need_auth: def.need_auth,
      request_params: def.request_params || '[]',
      response_example: def.response_example || '{}',
      response_fields: def.response_fields || '[]',
      error_responses: def.error_responses || '[]',
      business_logic: def.business_logic || ''
    }
  } else {
    // 新建模式：清空表单
    editing.value = false
    editingId.value = null
    form.value = {
      name: '',
      method: 'GET',
      path: '',
      description: '',
      category: '',
      need_auth: false,
      request_params: '[]',
      response_example: '{}',
      response_fields: '[]',
      error_responses: '[]',
      business_logic: ''
    }
  }
  showModal.value = true
}

/** 关闭表单弹窗 */
const closeModal = () => {
  showModal.value = false
}

/** 提交表单（新建 / 更新） */
const submitForm = async () => {
  // 基本校验
  if (!form.value.name.trim() || !form.value.path.trim()) {
    uni.showToast({ title: '请填写接口名称和路径', icon: 'none' })
    return
  }

  const params = {
    name: form.value.name.trim(),
    method: form.value.method,
    path: form.value.path.trim(),
    description: form.value.description,
    category: form.value.category,
    need_auth: form.value.need_auth,
    request_params: form.value.request_params,
    response_example: form.value.response_example,
    response_fields: form.value.response_fields,
    error_responses: form.value.error_responses,
    business_logic: form.value.business_logic
  }

  let result
  if (editing.value) {
    // 更新已有接口
    result = await request(`/api/v1/api-definitions/${editingId.value}`, 'PUT', params)
  } else {
    // 创建新接口
    result = await request('/api/v1/api-definitions', 'POST', params)
  }

  if (result.ok && result.data && result.data.code === 0) {
    uni.showToast({ title: editing.value ? '更新成功' : '创建成功' })
    closeModal()
    loadDefinitions()
  } else {
    uni.showToast({ title: `操作失败: ${result.data?.msg || result.error || '未知错误'}`, icon: 'none' })
  }
}

/** 确认删除（含二次确认） */
const confirmDelete = (def) => {
  uni.showModal({
    title: '确认删除',
    content: `确定要删除接口「${def.name}（${def.path}）」吗？`,
    success: async (res) => {
      if (res.confirm) {
        const result = await request(`/api/v1/api-definitions/${def.id}`, 'DELETE')
        if (result.ok && result.data && result.data.code === 0) {
          uni.showToast({ title: '已删除' })
          loadDefinitions()
        } else {
          uni.showToast({ title: `删除失败: ${result.data?.msg || result.error || '未知错误'}`, icon: 'none' })
        }
      }
    }
  })
}

/** 切换接口启用/禁用状态 */
const toggle = async (def) => {
  const result = await request(`/api/v1/api-definitions/${def.id}/toggle`, 'POST')
  if (result.ok && result.data && result.data.code === 0) {
    def.enabled = result.data.data?.enabled ?? !def.enabled
    uni.showToast({ title: def.enabled ? '已启用' : '已禁用', icon: 'none' })
  } else {
    uni.showToast({ title: '切换失败', icon: 'none' })
  }
}

// ==================== 接口测试 ====================

/** 测试调用指定接口 */
const testApi = async (def) => {
  testLoading.value[def.id] = true
  const result = await request(def.path, def.method)
  testLoading.value[def.id] = false
  testResults.value[def.id] = result
}

/** 关闭测试结果面板 */
const closeTest = (id) => {
  delete testResults.value[id]
}

/** 格式化测试结果为可读字符串 */
const formattedTestResult = (result) => {
  if (!result) return ''
  if (!result.ok) return `请求失败: ${result.error || '未知错误'}`
  try {
    return JSON.stringify(result.data, null, 2)
  } catch {
    return String(result.data)
  }
}

// ==================== 辅助方法 ====================

/** 根据 HTTP 方法返回对应的 CSS 类名 */
const methodClass = (method) => {
  const map = { GET: 'method-get', POST: 'method-post', PUT: 'method-put', DELETE: 'method-delete' }
  return map[method] || 'method-get'
}

/** 安全解析 JSON 字符串为对象 */
const safeParse = (str) => {
  try { return JSON.parse(str) } catch { return [] }
}

/** 解析请求参数 JSON → 数组 */
const parsedParams = (str) => {
  return safeParse(str)
}

/** 解析响应字段 JSON → 数组 */
const parsedFields = (str) => {
  return safeParse(str)
}

/** 解析错误码 JSON → 数组 */
const parsedErrors = (str) => {
  return safeParse(str)
}

/** 格式化 JSON 为缩进 2 空格的美观字符串 */
const formattedJson = (str) => {
  try { return JSON.stringify(JSON.parse(str), null, 2) } catch { return str }
}

/** 切换扩展内容（保留兼容） */
const toggleExpand = (def) => {
  toggleDetail(def)
}

// ==================== 初始化 ====================

onMounted(async () => {
  // 开发者模式访问守卫：无 dev:access 权限则返回
  if (!(await guardDevPage())) return
  loadDefinitions()
})
</script>

<style lang="scss" scoped>
.container {
  background: $bg-color;
  min-height: 100vh;
}

/* ==================== 工具栏 ==================== */
.toolbar {
  display: flex;
  align-items: center;
  padding: 20rpx;
  background: #fff;
  box-shadow: 0 2rpx 8rpx rgba(0,0,0,0.04);
}

.search-box {
  flex: 1;
}

.search-input {
  height: 64rpx;
  border-radius: 32rpx;
  background: $bg-color;
  padding: 0 32rpx;
  font-size: 26rpx;
}

.btn-new {
  flex-shrink: 0;
  margin-left: 20rpx;
  background: $primary-color;
  color: #fff;
  font-size: 26rpx;
  padding: 12rpx 24rpx;
  border-radius: 32rpx;
  border: none;
}

/* ==================== 分类标签 ==================== */
.category-tabs {
  white-space: nowrap;
  background: #fff;
  padding: 0 20rpx 16rpx;
}

.tabs-inner {
  display: inline-flex;
  gap: 16rpx;
}

.tab {
  font-size: 24rpx;
  padding: 8rpx 24rpx;
  border-radius: 24rpx;
  background: $bg-color;
  color: $text-color-secondary;
  flex-shrink: 0;
}

.tab.active {
  background: rgba($primary-color, 0.1);
  color: $primary-color;
  font-weight: 600;
}

/* ==================== 接口列表 ==================== */
.list {
  padding: 20rpx;
}

.api-item {
  background: #fff;
  border-radius: 12rpx;
  padding: 24rpx;
  margin-bottom: 16rpx;
  box-shadow: 0 2rpx 8rpx rgba(0,0,0,0.04);
}

.api-item.disabled {
  opacity: 0.5;
}

.api-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8rpx;
}

.api-head-left {
  display: flex;
  align-items: center;
  gap: 12rpx;
  flex: 1;
  min-width: 0;
}

.api-head-right {
  flex-shrink: 0;
  margin-left: 12rpx;
}

/* ==================== 方法标签 ==================== */
.method-tag {
  font-size: 20rpx;
  font-weight: bold;
  padding: 4rpx 12rpx;
  border-radius: 6rpx;
  color: #fff;
  flex-shrink: 0;
}

.method-get {
  background: $success-color;
}

.method-post {
  background: $primary-color;
}

.method-put {
  background: $warning-color;
}

.method-delete {
  background: $error-color;
}

.api-name {
  font-size: 28rpx;
  font-weight: 600;
  color: $text-color;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.api-path {
  font-size: 22rpx;
  color: $primary-color;
  background: rgba($primary-color, 0.08);
  padding: 4rpx 12rpx;
  border-radius: 6rpx;
  display: inline-block;
  margin-bottom: 8rpx;
  font-family: monospace;
}

.api-desc {
  font-size: 24rpx;
  color: $text-color-secondary;
  display: block;
  margin-bottom: 12rpx;
  line-height: 1.5;
}

/* ==================== 操作按钮 ==================== */
.api-actions {
  display: flex;
  gap: 12rpx;
  margin-top: 12rpx;
}

.btn-detail {
  background: #f0f0f0;
  color: $text-color;
  font-size: 22rpx;
}

.btn-test {
  background: rgba($success-color, 0.1);
  color: $success-color;
  font-size: 22rpx;
}

.btn-test[disabled] {
  opacity: 0.5;
}

.btn-edit {
  background: rgba($primary-color, 0.1);
  color: $primary-color;
  font-size: 22rpx;
}

.btn-delete {
  background: rgba($error-color, 0.1);
  color: $error-color;
  font-size: 22rpx;
}

/* ==================== 详情展开面板 ==================== */
.detail-panel {
  margin-top: 20rpx;
  border-top: 1px solid $border-color;
  padding-top: 20rpx;
}

/* ==================== 测试结果面板 ==================== */
.test-panel {
  margin-top: 20rpx;
  border-top: 1px solid $success-color;
  padding-top: 20rpx;
}

.test-header {
  display: flex;
  align-items: center;
  gap: 12rpx;
  margin-bottom: 12rpx;
}

.test-title {
  font-size: 24rpx;
  font-weight: 600;
  color: $text-color;
}

.test-status {
  font-size: 22rpx;
  font-weight: bold;
  padding: 2rpx 12rpx;
  border-radius: 6rpx;
  font-family: monospace;
}

.status-ok {
  background: rgba($success-color, 0.12);
  color: $success-color;
}

.status-fail {
  background: rgba($error-color, 0.12);
  color: $error-color;
}

.btn-close-test {
  margin-left: auto;
  background: #f0f0f0;
  color: $text-color-secondary;
  font-size: 20rpx;
}

.detail-section {
  margin-bottom: 20rpx;

  &:last-child {
    margin-bottom: 0;
  }
}

.detail-title {
  font-size: 24rpx;
  font-weight: 600;
  color: $text-color;
  display: block;
  margin-bottom: 12rpx;
  padding-bottom: 8rpx;
  border-bottom: 1px dashed $border-color;
}

.param-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  padding: 8rpx 0;
  font-size: 22rpx;
  gap: 8rpx;
}

.param-name {
  font-weight: 600;
  color: $text-color;
  font-family: monospace;
}

.param-type {
  color: $success-color;
  background: rgba($success-color, 0.08);
  padding: 2rpx 8rpx;
  border-radius: 4rpx;
  font-family: monospace;
  font-size: 20rpx;
}

.param-required {
  color: $error-color;
  font-size: 18rpx;
  font-weight: bold;
}

.param-desc {
  color: $text-color-secondary;
  flex-basis: 100%;
}

.error-code {
  color: $error-color;
  font-weight: 600;
  font-family: monospace;
}

.error-msg {
  color: $text-color;
  font-weight: 500;
}

.error-cause {
  color: $text-color-secondary;
  flex-basis: 100%;
  font-size: 20rpx;
}

.code-block {
  background: #1e1e2e;
  color: #cdd6f4;
  padding: 16rpx;
  border-radius: 8rpx;
  font-family: monospace;
  font-size: 20rpx;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-all;
  overflow-x: auto;
}

/* ==================== 空状态 ==================== */
.empty-state {
  padding: 120rpx 40rpx;
  text-align: center;
}

.empty-state text {
  font-size: 28rpx;
  color: $text-color-secondary;
}

/* ==================== 弹窗遮罩 ==================== */
.modal-mask {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0,0,0,0.5);
  z-index: 999;
  display: flex;
  justify-content: center;
  align-items: flex-start;
  padding-top: 60rpx;
}

.modal-card {
  background: #fff;
  border-radius: 16rpx;
  padding: 32rpx;
  width: 90%;
  max-height: 80vh;
  overflow-y: auto;
  box-shadow: 0 8rpx 32rpx rgba(0,0,0,0.12);
}

.modal-title {
  font-size: 34rpx;
  font-weight: bold;
  color: $text-color;
  display: block;
  margin-bottom: 24rpx;
  text-align: center;
}

/* ==================== 表单 ==================== */
.form-group {
  margin-bottom: 20rpx;
}

.form-label {
  font-size: 26rpx;
  font-weight: 500;
  color: $text-color;
  display: block;
  margin-bottom: 8rpx;
}

.form-input {
  height: 72rpx;
  border: 1px solid $border-color;
  border-radius: 10rpx;
  padding: 0 16rpx;
  font-size: 26rpx;
  background: #fff;
}

.form-textarea {
  border: 1px solid $border-color;
  border-radius: 10rpx;
  padding: 16rpx;
  font-size: 26rpx;
  background: #fff;
  width: calc(100% - 32rpx);
  min-height: 100rpx;
}

.code-area {
  font-family: monospace;
  font-size: 22rpx;
  min-height: 140rpx;
}

.logic-area {
  font-family: 'Courier New', monospace;
  font-size: 22rpx;
  min-height: 280rpx;
  background: #1e1e2e;
  color: #cdd6f4;
  border-color: #313244;
}

.radio-label {
  margin-right: 32rpx;
  font-size: 26rpx;
  color: $text-color;
}

/* ==================== 弹窗按钮 ==================== */
.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 20rpx;
  margin-top: 32rpx;
}

.btn-cancel {
  background: #f0f0f0;
  color: $text-color-secondary;
  font-size: 28rpx;
  padding: 16rpx 40rpx;
  border-radius: 12rpx;
  border: none;
}

.btn-submit {
  background: $primary-color;
  color: #fff;
  font-size: 28rpx;
  padding: 16rpx 40rpx;
  border-radius: 12rpx;
  border: none;
}
</style>

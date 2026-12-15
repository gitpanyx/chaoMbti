<!--
  admin.vue - 管理后台页面
  负责：后端启停控制 / 数据库状态监控 / 数据重置 / 日志查看 / 接口测试
-->
<template>
  <view class="container">
    <!-- 页头 -->
    <view class="page-header">
      <text class="page-title">管理后台</text>
      <text class="page-desc">后端服务与数据库状态管理</text>
    </view>

    <!-- ==================== 1. 后端状态区域 ==================== -->
    <view class="card">
      <view class="card-header">
        <text class="card-title">后端状态</text>
        <view class="status-indicator">
          <view :class="['dot', backendRunning ? 'dot-green' : 'dot-red']"></view>
          <text :class="['status-text', backendRunning ? 'text-green' : 'text-red']">
            {{ backendRunning ? '运行中' : '已停止' }}
          </text>
        </view>
      </view>
      <view class="info-row" v-if="backendUrl">
        <text>后端地址: {{ backendUrl }}</text>
      </view>

      <!-- 后端控制按钮 -->
      <view class="btn-grid">
        <button class="btn-action btn-check" @tap="checkBackendStatus" :disabled="checking">
          {{ checking ? '检测中...' : '检测状态' }}
        </button>
        <button class="btn-action btn-start" @tap="startBackend" :disabled="backendRunning || starting">
          {{ starting ? '启动中...' : '启动后端' }}
        </button>
        <button class="btn-action btn-stop" @tap="stopBackend" :disabled="!backendRunning || stopping">
          {{ stopping ? '停止中...' : '停止后端' }}
        </button>
        <button class="btn-action btn-restart" @tap="restartBackend" :disabled="restarting">
          {{ restarting ? '重启中...' : '重启后端' }}
        </button>
      </view>
      <text class="result-msg" v-if="backendMsg">{{ backendMsg }}</text>
    </view>

    <!-- ==================== 2. 数据库状态区域 ==================== -->
    <view class="card">
      <view class="card-header">
        <text class="card-title">数据库状态</text>
        <view class="status-indicator">
          <view :class="['dot', dbConnected ? 'dot-green' : 'dot-red']"></view>
          <text :class="['status-text', dbConnected ? 'text-green' : 'text-red']">
            {{ dbConnected ? '已连接' : '连接失败' }}
          </text>
        </view>
      </view>

      <!-- 数据库详情网格 -->
      <view class="info-grid" v-if="dbConnected">
        <view class="info-item">
          <text class="info-label">主机</text>
          <text class="info-value">{{ dbInfo.host }}</text>
        </view>
        <view class="info-item">
          <text class="info-label">端口</text>
          <text class="info-value">{{ dbInfo.port }}</text>
        </view>
        <view class="info-item">
          <text class="info-label">库名</text>
          <text class="info-value">{{ dbInfo.dbName }}</text>
        </view>
        <view class="info-item">
          <text class="info-label">用户数</text>
          <text class="info-value">{{ dbInfo.userCount }}</text>
        </view>
      </view>
      <button class="btn-action btn-test full-width" @tap="testDbConnection" :disabled="testingDb">
        {{ testingDb ? '测试中...' : '测试连接' }}
      </button>
      <text class="result-msg" v-if="dbMsg">{{ dbMsg }}</text>
    </view>

    <!-- ==================== 3. 快捷操作区域 ==================== -->
    <view class="card">
      <view class="card-header">
        <text class="card-title">快捷操作</text>
      </view>
      <button class="btn-action btn-warn" @tap="resetData" :disabled="resetting">
        {{ resetting ? '执行中...' : '重置数据' }}
      </button>
      <button class="btn-action btn-info" @tap="viewLogs">
        查看日志
      </button>
      <button class="btn-action btn-test-api" @tap="goApiManager">
        接口管理
      </button>
      <button class="btn-action btn-test-api" @tap="apiTest" :disabled="apiTesting">
        {{ apiTesting ? '测试中...' : '接口测试' }}
      </button>

      <!-- 接口测试结果展示 -->
      <view class="api-results" v-if="apiResults.length > 0">
        <view v-for="(item, idx) in apiResults" :key="idx" class="api-result-item">
          <text :class="['result-tag', item.ok ? 'tag-ok' : 'tag-fail']">{{ item.ok ? 'PASS' : 'FAIL' }}</text>
          <text class="result-endpoint">{{ item.endpoint }}</text>
          <text class="result-msg-small">{{ item.msg }}</text>
        </view>
      </view>

      <text class="result-msg" v-if="actionMsg">{{ actionMsg }}</text>
    </view>
  </view>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { BASE_URL, request } from '@/utils/request.js'
import { guardDevPage } from '@/utils/adminGuard.js'

// ==================== 常量 ====================

const backendUrl = ref(BASE_URL)

// ==================== 后端状态 ====================

/** 后端是否在运行 */
const backendRunning = ref(false)
/** 是否正在检测 */
const checking = ref(false)
/** 是否正在启动 */
const starting = ref(false)
/** 是否正在停止 */
const stopping = ref(false)
/** 是否正在重启 */
const restarting = ref(false)
/** 后端操作结果消息 */
const backendMsg = ref('')

/** 检测后端连通性：调用 /api/login 验证 */
const checkBackendStatus = async () => {
  checking.value = true
  backendMsg.value = ''

  const result = await request('/api/v1/login', 'POST', { code: 'admin-check' })

  checking.value = false

  if (result.ok && result.data && result.data.code === 0) {
    backendRunning.value = true
    backendMsg.value = '后端服务运行正常'
  } else if (result.ok) {
    // 接口可达但返回异常（如数据库未连接）
    backendRunning.value = true
    backendMsg.value = `后端可达，响应: ${JSON.stringify(result.data)}`
  } else {
    backendRunning.value = false
    backendMsg.value = `连接失败: ${result.error}`
  }
}

/** 启动后端：调用管理接口 /api/admin/start */
const startBackend = async () => {
  starting.value = true
  backendMsg.value = ''

  const result = await request('/api/v1/admin/start', 'POST', { script: 'start.ps1' })

  starting.value = false

  if (result.ok && result.data && result.data.code === 0) {
    backendRunning.value = true
    backendMsg.value = '后端已启动'
  } else if (result.ok) {
    backendMsg.value = `请求已发出: ${result.data.msg || JSON.stringify(result.data)}`
  } else {
    backendMsg.value = `启动请求失败: ${result.error}`
  }
}

/** 停止后端：调用管理接口 /api/admin/stop */
const stopBackend = async () => {
  stopping.value = true
  backendMsg.value = ''

  const result = await request('/api/v1/admin/stop', 'POST', { process: 'mini-app.exe' })

  stopping.value = false

  if (result.ok && result.data && result.data.code === 0) {
    backendRunning.value = false
    backendMsg.value = '后端已停止'
  } else if (result.ok) {
    backendMsg.value = `请求已发出: ${result.data.msg || JSON.stringify(result.data)}`
  } else {
    backendMsg.value = `停止请求失败: ${result.error}`
  }
}

/** 重启后端：调用管理接口 /api/admin/restart */
const restartBackend = async () => {
  restarting.value = true
  backendMsg.value = ''

  const result = await request('/api/v1/admin/restart', 'POST')

  restarting.value = false

  if (result.ok && result.data && result.data.code === 0) {
    backendRunning.value = true
    backendMsg.value = '后端已重启'
  } else if (result.ok) {
    backendMsg.value = `请求已发出: ${result.data.msg || JSON.stringify(result.data)}`
  } else {
    backendMsg.value = `重启请求失败: ${result.error}`
  }
}

// ==================== 数据库状态 ====================

/** 数据库是否已连接 */
const dbConnected = ref(false)
/** 是否正在测试数据库连接 */
const testingDb = ref(false)
/** 数据库操作结果消息 */
const dbMsg = ref('')
/** 数据库连接信息 */
const dbInfo = ref({
  host: '192.168.x.x',
  port: '3306',
  dbName: 'mini_app',
  userCount: '--'
})

/** 测试数据库连接：调用 /api/user/info 验证读写能力 */
const testDbConnection = async () => {
  testingDb.value = true
  dbMsg.value = ''

  const result = await request('/api/v1/user/info', 'GET')

  testingDb.value = false

  if (result.ok && result.data && result.data.code === 0) {
    dbConnected.value = true
    dbMsg.value = '数据库连接正常，user 表可读写'

    const userData = result.data.data
    if (userData) {
      if (userData.id) {
        dbInfo.value.userCount = `≥${userData.id}`
      }
      if (userData.phone) {
        dbInfo.value.userCount = dbInfo.value.userCount + ` (最新: ${userData.nickname || userData.phone})`
      }
    }
  } else if (result.ok && result.data) {
    dbConnected.value = false
    dbMsg.value = `数据库查询异常: code=${result.data.code}, msg=${result.data.msg}`
  } else {
    dbConnected.value = false
    dbMsg.value = `连接失败: ${result.error}`
  }
}

// ==================== 快捷操作 ====================

/** 是否正在重置数据 */
const resetting = ref(false)
/** 是否正在测试接口 */
const apiTesting = ref(false)
/** 接口测试结果列表 */
const apiResults = ref([])
/** 操作结果消息 */
const actionMsg = ref('')

/** 重置数据：调用 /api/admin/reset-data 清空并重建用户表 */
const resetData = async () => {
  resetting.value = true
  actionMsg.value = ''

  const result = await request('/api/v1/admin/reset-data', 'POST')

  resetting.value = false

  if (result.ok && result.data && result.data.code === 0) {
    actionMsg.value = '数据已重置并重新插入测试用户'
  } else if (result.ok) {
    actionMsg.value = `重置结果: ${result.data.msg || JSON.stringify(result.data)}`
  } else {
    actionMsg.value = `重置请求失败: ${result.error}`
  }
}

/** 查看日志：调用 /api/admin/logs 获取服务器日志 */
const viewLogs = async () => {
  actionMsg.value = '正在获取日志...'

  const result = await request('/api/v1/admin/logs', 'GET')

  if (result.ok && result.data) {
    const logText = result.data.data || result.data.msg || JSON.stringify(result.data, null, 2)
    actionMsg.value = `日志内容:\n${logText}`
  } else {
    actionMsg.value = `获取日志失败: ${result.error || '后端未响应'}`
  }
}

/** 接口测试：快速依次测试 login / user/info / admin/status 三个核心接口 */
const apiTest = async () => {
  apiTesting.value = true
  apiResults.value = []
  actionMsg.value = ''

  // 测试 1: POST /api/login
  const r1 = await request('/api/v1/login', 'POST', { code: 'api-test' })
  apiResults.value.push({
    endpoint: 'POST /api/login',
    ok: r1.ok && r1.data && r1.data.code === 0,
    msg: r1.ok ? `响应码 ${r1.data.code}: ${r1.data.msg || 'ok'}` : r1.error
  })

  // 测试 2: GET /api/user/info（携带 Token）
  const r2 = await request('/api/v1/user/info', 'GET')
  apiResults.value.push({
    endpoint: 'GET /api/user/info',
    ok: r2.ok && r2.data && r2.data.code === 0,
    msg: r2.ok ? `响应码 ${r2.data.code}: ${r2.data.msg || 'ok'}` : r2.error
  })

  // 测试 3: GET /api/admin/status
  const r3 = await request('/api/v1/admin/status', 'GET')
  apiResults.value.push({
    endpoint: 'GET /api/admin/status',
    ok: r3.ok && r3.data && r3.data.code === 0,
    msg: r3.ok ? `响应码 ${r3.data.code || r3.statusCode}` : r3.error
  })

  apiTesting.value = false
}

/** 跳转接口管理页面 */
const goApiManager = () => {
  uni.navigateTo({ url: '/pages/api-manager/api-manager' })
}

/** 自动检测数据库状态（无需 Token）：调用 /api/admin/status */
const autoCheckDb = async () => {
  const result = await request('/api/v1/admin/status', 'GET')

  if (result.ok && result.data && result.data.code === 0) {
    const dbData = result.data.data.database
    dbConnected.value = dbData.connected
    dbInfo.value.host = dbData.host
    dbInfo.value.port = dbData.port
    dbInfo.value.dbName = dbData.db_name
    dbInfo.value.userCount = dbData.user_count
    if (dbData.connected) {
      dbMsg.value = `数据库连接正常 (用户数: ${dbData.user_count})`
    } else {
      dbMsg.value = '数据库连接失败'
    }
  }
}

// ==================== 初始化 ====================

onMounted(async () => {
  // 开发者模式访问守卫：无 dev:access 权限则返回
  if (!(await guardDevPage())) return
  checkBackendStatus()
  autoCheckDb()
})
</script>

<style lang="scss" scoped>
.container {
  padding: 32rpx;
  min-height: 100vh;
  background: $bg-color;
}

/* ==================== 页面头部 ==================== */
.page-header {
  text-align: center;
  padding: 40rpx 0 24rpx;
}

.page-title {
  font-size: 44rpx;
  font-weight: bold;
  color: $text-color;
  display: block;
}

.page-desc {
  font-size: 26rpx;
  color: $text-color-secondary;
  margin-top: 8rpx;
  display: block;
}

/* ==================== 卡片 ==================== */
.card {
  background: #fff;
  border-radius: 16rpx;
  padding: 28rpx;
  margin-bottom: 24rpx;
  box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.04);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24rpx;
  padding-bottom: 16rpx;
  border-bottom: 1px solid $border-color;
}

.card-title {
  font-size: 30rpx;
  font-weight: 600;
  color: $text-color;
}

/* ==================== 状态指示器 ==================== */
.status-indicator {
  display: flex;
  align-items: center;
}

.dot {
  width: 16rpx;
  height: 16rpx;
  border-radius: 50%;
  margin-right: 10rpx;
}

.dot-green {
  background: $success-color;
}

.dot-red {
  background: $error-color;
}

.status-text {
  font-size: 26rpx;
  font-weight: 500;
}

.text-green {
  color: $success-color;
}

.text-red {
  color: $error-color;
}

/* ==================== 信息行 ==================== */
.info-row {
  padding: 8rpx 0;
  font-size: 26rpx;
  color: $text-color-secondary;
  margin-bottom: 16rpx;
}

/* ==================== 数据库信息网格 ==================== */
.info-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16rpx;
  margin-bottom: 24rpx;
}

.info-item {
  background: $bg-color;
  border-radius: 12rpx;
  padding: 20rpx;
}

.info-label {
  font-size: 22rpx;
  color: $text-color-secondary;
  display: block;
  margin-bottom: 6rpx;
}

.info-value {
  font-size: 28rpx;
  font-weight: 600;
  color: $text-color;
  display: block;
}

/* ==================== 按钮网格 2x2 ==================== */
.btn-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16rpx;
}

.btn-action {
  font-size: 26rpx;
  padding: 20rpx;
  border-radius: 12rpx;
  border: none;
  text-align: center;
  color: #fff;
}

.btn-action[disabled] {
  opacity: 0.5;
}

.btn-check {
  background: $primary-color;
}

.btn-start {
  background: $success-color;
}

.btn-stop {
  background: $warning-color;
}

.btn-restart {
  background: #8b5cf6;
}

.btn-test {
  background: $primary-color;
}

.full-width {
  width: 100%;
  margin-top: 8rpx;
}

.btn-warn {
  background: $error-color;
  width: 100%;
  margin-bottom: 16rpx;
}

.btn-info {
  background: $text-color-secondary;
  width: 100%;
  margin-bottom: 16rpx;
}

.btn-test-api {
  background: linear-gradient(135deg, #667eea, #764ba2);
  width: 100%;
}

/* ==================== 结果消息 ==================== */
.result-msg {
  display: block;
  margin-top: 16rpx;
  padding: 16rpx;
  background: #f8f9fb;
  border-radius: 8rpx;
  font-size: 24rpx;
  color: $text-color-secondary;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-all;
}

/* ==================== 接口测试结果 ==================== */
.api-results {
  margin-top: 20rpx;
}

.api-result-item {
  display: flex;
  align-items: flex-start;
  padding: 16rpx 0;
  border-bottom: 1px solid #f0f0f0;

  &:last-child {
    border-bottom: none;
  }
}

.result-tag {
  font-size: 20rpx;
  font-weight: bold;
  padding: 4rpx 12rpx;
  border-radius: 6rpx;
  margin-right: 12rpx;
  flex-shrink: 0;
  line-height: 1.6;
}

.tag-ok {
  background: rgba($success-color, 0.15);
  color: $success-color;
}

.tag-fail {
  background: rgba($error-color, 0.15);
  color: $error-color;
}

.result-endpoint {
  font-size: 24rpx;
  color: $text-color;
  font-weight: 500;
  flex-shrink: 0;
  margin-right: 12rpx;
}

.result-msg-small {
  font-size: 22rpx;
  color: $text-color-secondary;
  word-break: break-all;
  flex: 1;
}
</style>

<!--
  index.vue - 应用首页
  负责：用户登录 / 数据概览 / 用户信息展示 / 服务状态监控
-->
<template>
  <view class="container">
    <!-- 顶栏：问候语 + 操作按钮 -->
    <view class="greeting">{{ greeting }}</view>
    <view class="top-bar">
      <view class="top-bar-actions">
        <button class="admin-btn" @tap="goAdmin">管理后台</button>
        <button class="admin-btn api-btn" @tap="goApiManager">接口管理</button>
        <button class="logout-btn" @tap="handleLogout">退出</button>
      </view>
    </view>

    <!-- 数据概览卡片（四维统计） -->
    <view class="overview-grid">
      <view class="stat-card">
        <text class="stat-value">{{ appStore.stats.todayVisits }}</text>
        <text class="stat-label">今日访问</text>
      </view>
      <view class="stat-card">
        <text class="stat-value">{{ appStore.stats.totalUsers }}</text>
        <text class="stat-label">总用户数</text>
      </view>
      <view class="stat-card">
        <text class="stat-value">{{ appStore.stats.totalOrders }}</text>
        <text class="stat-label">总订单数</text>
      </view>
      <view class="stat-card">
        <text class="stat-value">{{ appStore.stats.revenue }}</text>
        <text class="stat-label">营收(元)</text>
      </view>
    </view>

    <!-- 用户信息卡片 -->
    <view class="card">
      <text class="card-title">用户信息</text>
      <view class="info-row">
        <text>昵称: {{ authStore.userInfo.nickname || '开发用户' }}</text>
      </view>
      <view class="info-row">
        <text>角色: {{ authStore.userInfo.role || '普通用户' }}</text>
      </view>
      <view class="info-row">
        <text>用户列表: {{ userLists}}</text>
      </view>
      <view class="info-row">
        <text>Token: {{ authStore.tokenDisplay }}</text>
      </view>
    </view>

    <!-- 最近活动列表 -->
    <view class="card">
      <text class="card-title">最近活动</text>
      <view v-for="(item, idx) in appStore.recentActivities" :key="idx" class="activity-item">
        <view class="activity-dot"></view>
        <view class="activity-content">
          <text class="activity-title">{{ item.title }}</text>
          <text class="activity-time">{{ item.time }}</text>
        </view>
      </view>
    </view>

    <!-- 服务状态 -->
    <view class="card">
      <text class="card-title">服务状态</text>
      <view class="info-row">
        <text>后端地址: {{ BASE_URL }}</text>
      </view>
      <view class="info-row">
        <text>数据库: MySQL 8.4 (mini_app)</text>
      </view>
      <view class="info-row">
        <text>状态: {{ appStore.apiStatus }}</text>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { useAuthStore } from '@/stores/auth.js'
import { useAppStore } from '@/stores/app.js'
import { request, BASE_URL } from '@/utils/request.js'
import { guardDevPage } from '@/utils/adminGuard.js'
import { clearAdminSession } from '@/utils/adminRequest.js'

// ==================== Pinia Stores ====================

const authStore = useAuthStore()
const appStore = useAppStore()

// ==================== 响应式状态（页面局部） ====================

// 用户列表
const userLists = ref([])

// ==================== 计算属性 ====================

/** 根据当前时间生成问候语 */
const greeting = computed(() => {
  const hour = new Date().getHours()
  if (hour < 6) return '凌晨好'
  if (hour < 12) return '上午好'
  if (hour < 14) return '中午好'
  if (hour < 18) return '下午好'
  return '晚上好'
})

// ==================== 方法 ====================

/** 加载离线模拟数据 */
const loadMockData = () => {
  appStore.setStats({
    todayVisits: 1286,
    totalUsers: 31680,
    totalOrders: 5942,
    revenue: '218,950.50'
  })

  const now = new Date()
  const fmt = (d) => {
    const m = (d.getMonth() + 1).toString().padStart(2, '0')
    const day = d.getDate().toString().padStart(2, '0')
    const h = d.getHours().toString().padStart(2, '0')
    const min = d.getMinutes().toString().padStart(2, '0')
    return `${m}-${day} ${h}:${min}`
  }

  appStore.setRecentActivities([
    { title: '用户 admin 完成了订单 #5942', time: fmt(now) },
    { title: '新用户 zhangsan 注册成功', time: fmt(new Date(now - 1800000)) },
    { title: '系统定时任务：数据备份完成', time: fmt(new Date(now - 3600000)) },
    { title: '用户 lisi 提交了退款申请', time: fmt(new Date(now - 7200000)) },
    { title: '管理员更新了系统配置', time: fmt(new Date(now - 10800000)) }
  ])
}

const getUserLists = async () => {
  const result = await request('/api/v1/get_user', 'GET')
  if (result.ok && result.data.code === 0) {
    const d = result.data.data.list
    userLists.value = d.map(i => i.nickname).join(',')
    return
  }
  if (!result.ok) {
    console.error('获取用户列表失败', result.error)
  }
}

/** 从后端获取仪表盘数据，失败则降级为本地 mock */
const fetchDashboard = async () => {
  const result = await request('/api/v1/dashboard', 'GET')
  if (result.ok && result.data.code === 0) {
    const d = result.data.data
    appStore.setStats({
    todayVisits: d.stats.today_visits || '0',
    totalUsers: d.stats.total_users || 0,
    totalOrders: d.stats.total_orders || '0',
    revenue: d.stats.revenue || '0.00'
    })
    appStore.setRecentActivities(d.activities || [])
    return
  }
  if (!result.ok) {
    console.error('获取仪表盘数据失败', result.error)
  }
  loadMockData()
}

/** 检测后端状态：通过 /api/v1/user/info 验证连通性 */
const checkBackendStatus = async () => {
  const result = await request('/api/v1/user/info', 'GET')
  if (result.ok && result.data.code === 0) {
    appStore.setApiStatus('后端服务运行中')
    authStore.setUserInfo(result.data.data)
    return
  }
  appStore.setApiStatus('后端暂无响应（模拟模式运行中）')
}

/** 从后端获取当前用户信息 */
const fetchUserInfo = async () => {
  if (!authStore.token) return
  const result = await request('/api/v1/user/info', 'GET')
  if (result.ok && result.data.code === 0) {
    authStore.setUserInfo(result.data.data)
  } else if (!result.ok) {
    console.error('获取用户信息失败', result.error)
  }
}

/** 跳转管理后台页面 */
const goAdmin = () => {
  uni.navigateTo({ url: '/pages/admin/admin' })
}

/** 跳转接口管理页面 */
const goApiManager = () => {
  uni.navigateTo({ url: '/pages/api-manager/api-manager' })
}

/** 跳转 MBTI 测试页面 */
const goMbti = () => {
  uni.navigateTo({ url: '/pages/mbti/mbti' })
}

/** 退出登录：清除 Token、状态，跳转登录页 */
const handleLogout = () => {
  authStore.clearToken()
  // C 端退出登录时一并清除管理员会话，避免开发者模式跟随会话残留
  clearAdminSession()
  appStore.resetAll()
  userLists.value = []
  uni.redirectTo({ url: '/pages/login/login' })
}

// ==================== 初始化 ====================

onLoad(async () => {
  // 未登录则跳转到登录页
  if (!authStore.loggedIn) {
    uni.redirectTo({ url: '/pages/login/login' })
    return
  }
  // 开发者模式访问守卫：无 dev:access 权限则返回
  if (!(await guardDevPage())) return
  // 已登录则加载数据
  fetchUserInfo()
  fetchDashboard()
  getUserLists()
  checkBackendStatus()
})
</script>

<style lang="scss" scoped>
.container {
  padding: 32rpx;
  min-height: 100vh;
  background: #f5f6fa;
  transform: translateZ(0);
  -webkit-transform: translateZ(0);
}

/* ==================== 未登录欢迎区 ==================== */
.welcome-area {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.header {
  text-align: center;
  padding: 120rpx 0 80rpx;
}

.title {
  font-size: 52rpx;
  font-weight: bold;
  color: $primary-color;
  display: block;
}

.subtitle {
  font-size: 26rpx;
  color: $text-color-secondary;
  margin-top: 16rpx;
  display: block;
}

.mock-hint {
  font-size: 24rpx;
  color: #999;
  margin-top: 20rpx;
}

/* ==================== 顶部栏 ==================== */
.top-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24rpx 0;
  margin-bottom: 24rpx;
}

.greeting {
  font-size: 36rpx;
  font-weight: 600;
  color: #333;
}

.top-bar-actions {
  display: flex;
  align-items: center;
  gap: 16rpx;
  flex-wrap: nowrap;
}

.admin-btn {
  background: $primary-color;
  color: #fff;
  font-size: 26rpx;
  padding: 12rpx 28rpx;
  border-radius: 32rpx;
  border: none;
  white-space: nowrap;
  flex-shrink: 0;
}

.api-btn {
  background: #43e97b;
  color: #333;
}

.logout-btn {
  background: #fff;
  color: #666;
  font-size: 26rpx;
  padding: 12rpx 28rpx;
  border-radius: 32rpx;
  border: 1px solid #ddd;
  white-space: nowrap;
  flex-shrink: 0;
}

/* ==================== 数据概览网格 ==================== */
.overview-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20rpx;
  margin-bottom: 32rpx;
  transform: translateZ(0);
}

.stat-card {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 16rpx;
  padding: 28rpx;
  color: #fff;
  transform: translateZ(0);
  will-change: transform;
}

.stat-card:nth-child(2) {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
}

.stat-card:nth-child(3) {
  background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
}

.stat-card:nth-child(4) {
  background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%);
}

.stat-value {
  font-size: 44rpx;
  font-weight: bold;
  display: block;
  margin-bottom: 8rpx;
}

.stat-label {
  font-size: 24rpx;
  opacity: 0.9;
}

/* ==================== 通用卡片 ==================== */
.card {
  background: #fff;
  border-radius: 16rpx;
  padding: 28rpx;
  margin-bottom: 24rpx;
  box-shadow: 0 1rpx 4rpx rgba(0, 0, 0, 0.03);
  transform: translateZ(0);
}

.card-title {
  font-size: 30rpx;
  font-weight: 600;
  color: #333;
  display: block;
  margin-bottom: 20rpx;
  padding-bottom: 16rpx;
  border-bottom: 1px solid #f0f0f0;
}

.info-row {
  padding: 10rpx 0;
  font-size: 26rpx;
  color: $text-color-secondary;
}

/* ==================== 最近活动 ==================== */
.activity-item {
  display: flex;
  align-items: flex-start;
  padding: 16rpx 0;
  border-bottom: 1rpx solid #f8f8f8;

  &:last-child {
    border-bottom: none;
  }
}

.activity-dot {
  width: 12rpx;
  height: 12rpx;
  border-radius: 50%;
  background: $primary-color;
  margin-top: 10rpx;
  margin-right: 16rpx;
  flex-shrink: 0;
}

.activity-content {
  flex: 1;
}

.activity-title {
  font-size: 26rpx;
  color: #333;
  display: block;
  line-height: 1.5;
}

.activity-time {
  font-size: 22rpx;
  color: #999;
  margin-top: 4rpx;
  display: block;
}

/* ==================== 登录按钮 ==================== */
.btn-primary {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #fff;
  border-radius: 48rpx;
  font-size: 34rpx;
  padding: 28rpx;
  width: 100%;
  max-width: 500rpx;
  box-shadow: 0 8rpx 24rpx rgba(102, 126, 234, 0.4);
}
</style>

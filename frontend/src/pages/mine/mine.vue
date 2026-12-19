<!--
  mine.vue - 我的
  用户信息 / 人格档案 / 人格合盘 / 开发者模式入口
-->
<template>
  <view class="mine">
    <!-- 用户卡片 -->
    <view class="user-card">
      <view class="avatar">🙂</view>
      <view class="user-info">
        <text class="user-name">{{ nickname }}</text>
        <text class="user-sub">{{ subText }}</text>
      </view>
    </view>

    <!-- 我的功能 -->
    <view class="menu-group">
      <view class="menu-item" @tap="goArchive">
        <text class="menu-icon">📜</text>
        <text class="menu-label">我的人格档案</text>
        <text class="menu-arrow">›</text>
      </view>
      <view class="menu-item" @tap="goRelation">
        <text class="menu-icon">💞</text>
        <text class="menu-label">人格合盘</text>
        <text class="menu-arrow">›</text>
      </view>
      <view class="menu-item" @tap="goTeashop">
        <text class="menu-icon">🫖</text>
        <text class="menu-label">{{ persona.shopName }}</text>
        <text class="menu-arrow">›</text>
      </view>
      <view class="menu-item" @tap="openBindPhone">
        <text class="menu-icon">📱</text>
        <text class="menu-label">手机号</text>
        <text class="menu-value">{{ maskedPhone || '未绑定' }}</text>
        <text class="menu-arrow">›</text>
      </view>
    </view>

    <!-- 开发者模式（仅对拥有 dev:access 权限的管理员可见，C 端用户不显示） -->
    <template v-if="devState === 'granted'">
      <view class="group-title">开发者模式</view>
      <view class="menu-group">
        <view class="menu-item" @tap="goIndex">
          <text class="menu-icon">📊</text>
          <text class="menu-label">系统概览</text>
          <text class="menu-arrow">›</text>
        </view>
        <view class="menu-item" @tap="goAdmin">
          <text class="menu-icon">⚙️</text>
          <text class="menu-label">管理后台</text>
          <text class="menu-arrow">›</text>
        </view>
        <view class="menu-item" @tap="goApiManager">
          <text class="menu-icon">🔌</text>
          <text class="menu-label">接口管理</text>
          <text class="menu-arrow">›</text>
        </view>
        <view class="menu-item" @tap="goProjects">
          <text class="menu-icon">📦</text>
          <text class="menu-label">我的项目</text>
          <text class="menu-arrow">›</text>
        </view>
      </view>
    </template>

    <button class="logout-btn" @tap="logout">退出登录</button>

    <!-- 绑定手机号弹窗 -->
    <view v-if="bindShow" class="bind-mask">
      <view class="bind-card">
        <text class="bind-title">绑定手机号</text>
        <text class="bind-tip">绑定后可跨设备找回你的人格档案</text>
        <SmsForm submit-text="确认绑定" @success="onBindSuccess" />
        <text class="bind-cancel" @tap="bindShow = false">稍后再说</text>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { useAuthStore } from '@/stores/auth.js'
import { request } from '@/utils/request.js'
import { persona } from '@/utils/ip.js'
import { devEntryState, checkDevAccess } from '@/utils/adminGuard.js'
import { clearAdminSession } from '@/utils/adminRequest.js'
import SmsForm from '@/components/SmsForm.vue'

const authStore = useAuthStore()
const profile = ref({})

/** 绑定手机号弹窗开关 */
const bindShow = ref(false)

// 开发者模式入口状态：hidden（隐藏，含 C 端用户）/ granted（管理员已授权）
const devState = ref('hidden')

async function refreshDevState() {
  if (devEntryState() !== 'granted') {
    devState.value = 'hidden'
    return
  }
  devState.value = (await checkDevAccess()) ? 'granted' : 'hidden'
}

const nickname = computed(() => profile.value.nickname || authStore.userInfo.nickname || '潮汕后生仔')
const subText = computed(() => {
  if (!authStore.loggedIn) return '未登录'
  return profile.value.phone || '胶己人'
})

/** 脱敏展示已绑定的手机号 */
const maskedPhone = computed(() => {
  const p = profile.value.phone || authStore.userInfo.phone || ''
  return p ? `${p.slice(0, 3)}****${p.slice(7)}` : ''
})

const fetchUserInfo = async () => {
  if (!authStore.token) return
  const res = await request('/api/v1/user/info', 'GET')
  if (res.ok && res.data && res.data.code === 0) {
    profile.value = res.data.data
    authStore.setUserInfo(res.data.data)
  }
}

const goArchive = () => uni.navigateTo({ url: '/pages/archive/archive' })
const goRelation = () => uni.navigateTo({ url: '/pages/relation/relation' })
const goTeashop = () => uni.switchTab({ url: '/pages/teashop/teashop' })
const goIndex = () => uni.navigateTo({ url: '/pages/index/index' })
const goAdmin = () => uni.navigateTo({ url: '/pages/admin/admin' })
const goApiManager = () => uni.navigateTo({ url: '/pages/api-manager/api-manager' })
const goProjects = () => uni.navigateTo({ url: '/pages/projects/projects' })

/** 打开绑定手机号弹窗（已绑定则不再重复绑定） */
const openBindPhone = () => {
  if (maskedPhone.value) {
    uni.showToast({ title: '已绑定手机号', icon: 'none' })
    return
  }
  bindShow.value = true
}

const onBindSuccess = async () => {
  bindShow.value = false
  await fetchUserInfo()
  uni.showToast({ title: '绑定成功', icon: 'none' })
}

const logout = () => {
  authStore.clearToken()
  // C 端退出登录时一并清除管理员会话，避免开发者模式跟随会话残留
  clearAdminSession()
  profile.value = {}
  uni.redirectTo({ url: '/pages/login/login' })
}

onShow(() => {
  if (!authStore.loggedIn) {
    uni.redirectTo({ url: '/pages/login/login' })
    return
  }
  fetchUserInfo()
  refreshDevState()
})
</script>

<style lang="scss" scoped>
.mine {
  position: relative;
  padding: 32rpx;
  min-height: 100vh;
  overflow: hidden;
  background: linear-gradient(170deg, #eef4f8 0%, #f6f7fb 45%, #fdf1f5 100%);
}

/* 用户卡片 */
.user-card {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  background: linear-gradient(135deg, #2dd4bf 0%, #0ea5e9 100%);
  border-radius: 32rpx;
  padding: 44rpx 36rpx;
  margin-bottom: 32rpx;
  box-shadow: 0 16rpx 40rpx rgba(14, 165, 233, 0.24);
}

.avatar {
  width: 108rpx;
  height: 108rpx;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.25);
  border: 1rpx solid rgba(255, 255, 255, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 56rpx;
  margin-right: 28rpx;
}

.user-info {
  display: flex;
  flex-direction: column;
}

.user-name {
  font-size: 36rpx;
  font-weight: bold;
  color: #fff;
}

.user-sub {
  font-size: 24rpx;
  color: rgba(255, 255, 255, 0.85);
  margin-top: 10rpx;
}

/* 菜单 */
.group-title {
  position: relative;
  z-index: 1;
  font-size: 26rpx;
  color: #94a3b8;
  margin: 32rpx 8rpx 16rpx;
}

.menu-group {
  position: relative;
  z-index: 1;
  background: rgba(255, 255, 255, 0.72);
  backdrop-filter: blur(20px);
  border: 1rpx solid rgba(255, 255, 255, 0.85);
  border-radius: 28rpx;
  overflow: hidden;
  box-shadow: 0 12rpx 40rpx rgba(15, 23, 42, 0.06);
}

.menu-item {
  display: flex;
  align-items: center;
  padding: 32rpx 32rpx;
  border-bottom: 1rpx solid rgba(15, 23, 42, 0.05);

  &:last-child {
    border-bottom: none;
  }

  &:active {
    background: rgba(14, 165, 164, 0.06);
  }
}

.menu-icon {
  font-size: 40rpx;
  margin-right: 24rpx;
}

.menu-label {
  flex: 1;
  font-size: 30rpx;
  color: #1e293b;
}

.menu-arrow {
  font-size: 34rpx;
  color: #cbd5e1;
}

.menu-value {
  font-size: 26rpx;
  color: #94a3b8;
  margin-right: 12rpx;
}

/* 绑定手机号弹窗 */
.bind-mask {
  position: fixed;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 99;
  background: rgba(15, 23, 42, 0.45);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 48rpx;
}

.bind-card {
  width: 100%;
  max-width: 600rpx;
  background: #fff;
  border-radius: 32rpx;
  padding: 48rpx 40rpx 32rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.bind-title {
  font-size: 34rpx;
  font-weight: 700;
  color: #1e293b;
}

.bind-tip {
  font-size: 24rpx;
  color: #94a3b8;
  margin: 16rpx 0 36rpx;
}

.bind-cancel {
  margin-top: 28rpx;
  font-size: 26rpx;
  color: #94a3b8;
}

/* 退出 */
.logout-btn {
  position: relative;
  z-index: 1;
  margin-top: 48rpx;
  background: rgba(255, 255, 255, 0.8);
  color: #0f766e;
  font-size: 30rpx;
  border-radius: 999rpx;
  border: 2rpx solid rgba(14, 165, 164, 0.3);
  padding: 24rpx 0;
}
</style>

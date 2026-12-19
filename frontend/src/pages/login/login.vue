<!--
  login.vue - 登录页面
  负责：用户登录，登录成功后跳转到首页
-->
<template>
  <view class="container">
    <!-- 背景光斑 -->
    <view class="blob blob-a"></view>
    <view class="blob blob-b"></view>

    <view class="welcome-area">
      <view class="glass-card">
        <view class="header">
          <text class="title">潮汕人格</text>
          <text class="subtitle">{{ ui.loginSubtitle }}</text>
        </view>
        <button class="btn-primary" :disabled="loading" @tap="handleLogin">
          {{ loading ? '进入中...' : '开始体验' }}
        </button>
        <!-- #ifdef H5 -->
        <text class="mock-hint">游客数据会保存在当前浏览器，登录后自动绑定手机号</text>
        <!-- #endif -->
        <!-- #ifndef H5 -->
        <text class="mock-hint">使用微信登录</text>
        <!-- #endif -->

        <view class="divider">
          <view class="divider-line"></view>
          <text class="divider-text">或手机号登录</text>
          <view class="divider-line"></view>
        </view>

        <SmsForm submit-text="登录 / 绑定手机号" @success="onSmsSuccess" />
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { wxLogin } from '@/utils/auth.js'
import { clearAdminSession } from '@/utils/adminRequest.js'
import { ui } from '@/utils/ip.js'
import SmsForm from '@/components/SmsForm.vue'

const loading = ref(false)

/**
 * 微信登录 — 调用自动登录模块
 * 获取 wx.login code → 后端换取 JWT → 跳转首页
 */
const handleLogin = async () => {
  loading.value = true

  const result = await wxLogin({ forceRefresh: true })
  loading.value = false

  if (result.success) {
    // C 端登录成功即代表当前以 C 端身份使用，清除可能残留的管理员会话，
    // 确保「开发者模式」只在该浏览器通过管理员登录后才出现。
    clearAdminSession()
    uni.switchTab({ url: '/pages/home/home' })
    return
  }

  uni.showToast({ title: result.error || '登录失败', icon: 'none' })
}

/**
 * 手机号验证码登录成功 — 与微信/游客登录保持一致：清理管理员会话后进入首页
 */
const onSmsSuccess = () => {
  clearAdminSession()
  uni.switchTab({ url: '/pages/home/home' })
}
</script>

<style lang="scss" scoped>
.container {
  position: relative;
  padding: 32rpx;
  min-height: 100vh;
  overflow: hidden;
  background: linear-gradient(170deg, #eef4f8 0%, #f6f7fb 45%, #fdf1f5 100%);
  display: flex;
  align-items: center;
  justify-content: center;
}

/* 背景光斑 */
.blob {
  position: absolute;
  border-radius: 50%;
  filter: blur(80rpx);
  opacity: 0.55;
  z-index: 0;
  pointer-events: none;
}
.blob-a { width: 460rpx; height: 460rpx; top: -120rpx; right: -140rpx; background: #99f6e4; }
.blob-b { width: 400rpx; height: 400rpx; bottom: -100rpx; left: -140rpx; background: #bae6fd; }

.welcome-area {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 100%;
}

.glass-card {
  width: 100%;
  max-width: 560rpx;
  padding: 72rpx 48rpx 56rpx;
  background: rgba(255, 255, 255, 0.72);
  backdrop-filter: blur(24px);
  border: 1rpx solid rgba(255, 255, 255, 0.85);
  border-radius: 40rpx;
  box-shadow: 0 20rpx 60rpx rgba(15, 23, 42, 0.08);
  display: flex;
  flex-direction: column;
  align-items: center;
}

.header {
  text-align: center;
  padding: 40rpx 0 64rpx;
}

.title {
  font-size: 56rpx;
  font-weight: 900;
  letter-spacing: 4rpx;
  background: linear-gradient(135deg, #2dd4bf, #0ea5e9);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
  display: block;
}

.subtitle {
  font-size: 26rpx;
  color: #64748b;
  margin-top: 20rpx;
  display: block;
}

.mock-hint {
  font-size: 24rpx;
  color: #94a3b8;
  margin-top: 24rpx;
}

/* 登录方式分隔线 */
.divider {
  display: flex;
  align-items: center;
  width: 100%;
  margin: 40rpx 0 32rpx;
}

.divider-line {
  flex: 1;
  height: 1rpx;
  background: rgba(15, 23, 42, 0.1);
}

.divider-text {
  font-size: 24rpx;
  color: #94a3b8;
  margin: 0 20rpx;
  white-space: nowrap;
}

.btn-primary {
  background: linear-gradient(135deg, #2dd4bf 0%, #0ea5e9 100%);
  color: #fff;
  border-radius: 999rpx;
  font-size: 34rpx;
  font-weight: 600;
  padding: 28rpx;
  width: 100%;
  border: none;
  box-shadow: 0 12rpx 28rpx rgba(14, 165, 233, 0.3);
}
</style>

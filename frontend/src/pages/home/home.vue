<!--
  home.vue - 潮汕人格 · 产品首页
  潮汕主题门面：鉴定入口 / 活头仔的小馆 / 人格合盘 / 人格图鉴 / 开发者模式
-->
<template>
  <view class="home">
    <!-- 背景光斑（玻璃拟态背景层） -->
    <view class="blob blob-a"></view>
    <view class="blob blob-b"></view>
    <view class="blob blob-c"></view>

    <!-- 顶部品牌 -->
    <view class="hero" :style="{ paddingTop: (statusBarHeight + 14) + 'px' }">
      <view class="brand">
        <text class="brand-name">潮汕人格</text>
        <text class="brand-slogan">食未 · 胶己人</text>
      </view>

      <view class="hero-main">
        <text class="hero-title">你是哪款潮汕人？</text>
        <text class="hero-sub">10 种地道方言性格 · 15 题揭晓你的灵魂底色</text>
        <button class="hero-cta" @tap="goMbti">开始鉴定 →</button>
      </view>
    </view>

    <!-- 功能入口 -->
    <view class="section">
      <view class="feature-list">
        <view class="feature-card" @tap="goTeashop">
          <image class="feature-icon-wrap teashop" src="/static/avatar/huotouzai.jpg" mode="aspectFill" />
          <view class="feature-text">
            <text class="feature-title">{{ persona.shopName }}</text>
            <text class="feature-desc">{{ ui.homeFeatureDesc }}</text>
          </view>
          <text class="feature-arrow">›</text>
        </view>
        <view class="feature-card" @tap="goRelation">
          <view class="feature-icon-wrap relation">💞</view>
          <view class="feature-text">
            <text class="feature-title">人格合盘</text>
            <text class="feature-desc">看看你俩合不合得来</text>
          </view>
          <text class="feature-arrow">›</text>
        </view>
        <view class="feature-card" @tap="goArchive">
          <view class="feature-icon-wrap archive">📜</view>
          <view class="feature-text">
            <text class="feature-title">人格档案</text>
            <text class="feature-desc">记录你每一次鉴定</text>
          </view>
          <text class="feature-arrow">›</text>
        </view>
      </view>
    </view>

    <!-- 人格图鉴 -->
    <view class="section">
      <view class="section-head">
        <text class="section-title">潮汕人格图鉴</text>
        <text class="section-more" @tap="goMbti">去测测 ›</text>
      </view>
      <scroll-view class="label-scroll" scroll-x show-scrollbar="false">
        <view class="label-row">
          <view class="label-card" v-for="item in labels" :key="item.key">
            <text class="label-name">{{ item.key }}</text>
            <text class="label-desc">{{ item.desc }}</text>
          </view>
        </view>
      </scroll-view>
    </view>

    <!-- 开发者模式（仅对拥有 dev:access 权限的管理员可见，C 端用户不显示） -->
    <view class="dev-entry" v-if="devState === 'granted'" @tap="goDev">
      <text class="dev-text">🛠 开发者模式（系统概览 / 管理后台 / 接口管理）</text>
      <text class="dev-arrow">›</text>
    </view>

    <view class="footer">
      <text class="footer-text">{{ persona.footerSlogan }}</text>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'
import { request } from '@/utils/request.js'
import { persona, ui } from '@/utils/ip.js'
import { devEntryState, checkDevAccess } from '@/utils/adminGuard.js'

const statusBarHeight = ref(20)

// 开发者模式入口状态：hidden（隐藏，含 C 端用户）/ granted（管理员已授权）
const devState = ref('hidden')

/** 刷新开发者模式入口状态：仅管理员会话才向后端权威确认，其余一律隐藏 */
async function refreshDevState() {
  if (devEntryState() !== 'granted') {
    devState.value = 'hidden'
    return
  }
  devState.value = (await checkDevAccess()) ? 'granted' : 'hidden'
}

// 人格图鉴兜底数据（接口不可用时展示）
const fallbackLabels = [
  { key: '咸涩佬', desc: '一分钱能攥出汗' },
  { key: '大炮嘴', desc: '人形自走吹风机' },
  { key: '大柴', desc: '反射弧绕地球两圈' },
  { key: '猴囝心性', desc: '急性子晚期' },
  { key: '大细目', desc: '双标艺术家' },
  { key: '阴心人', desc: '表里不一的高手' },
  { key: '大头好脸', desc: '面子比命贵' },
  { key: '怂仔', desc: '怂字从心' },
  { key: '精钻仔', desc: '人精中的战斗精' },
  { key: '硬虎', desc: '十台拖拉机拉不回' }
]
const labels = ref(fallbackLabels)

const fetchLabels = async () => {
  const res = await request('/api/v1/personality/labels', 'GET')
  if (res.ok && res.data && res.data.code === 0 && res.data.data.list) {
    labels.value = res.data.data.list
  }
}

const goMbti = () => uni.switchTab({ url: '/pages/mbti/mbti' })
const goTeashop = () => uni.switchTab({ url: '/pages/teashop/teashop' })
const goRelation = () => uni.navigateTo({ url: '/pages/relation/relation' })
const goArchive = () => uni.navigateTo({ url: '/pages/archive/archive' })
const goDev = () => uni.navigateTo({ url: '/pages/index/index' })

onLoad(() => {
  try {
    const info = uni.getSystemInfoSync()
    statusBarHeight.value = info.statusBarHeight || 20
  } catch (e) {
    statusBarHeight.value = 20
  }
  fetchLabels()
})

// 每次显示时刷新（如从管理员登录页返回后即时更新入口）
onShow(() => {
  refreshDevState()
})
</script>

<style lang="scss" scoped>
.home {
  min-height: 100vh;
  position: relative;
  overflow: hidden;
  padding-bottom: 40rpx;
  background: linear-gradient(170deg, #eef4f8 0%, #f6f7fb 45%, #fdf1f5 100%);
}

/* ==================== 背景光斑 ==================== */
.blob {
  position: absolute;
  border-radius: 50%;
  filter: blur(70rpx);
  opacity: 0.55;
  z-index: 0;
  pointer-events: none;
}

.blob-a { width: 420rpx; height: 420rpx; top: -140rpx; right: -120rpx; background: #99f6e4; }
.blob-b { width: 380rpx; height: 380rpx; top: 300rpx; left: -150rpx; background: #bae6fd; }
.blob-c { width: 340rpx; height: 340rpx; top: 760rpx; right: -130rpx; background: #fbcfe8; }

/* ==================== Hero ==================== */
.hero {
  position: relative;
  z-index: 1;
  padding: 0 40rpx 40rpx;
}

.brand {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  padding-top: 12rpx;
}

.brand-name {
  font-size: 34rpx;
  font-weight: 800;
  color: #0f172a;
  letter-spacing: 2rpx;
}

.brand-slogan {
  font-size: 24rpx;
  color: #64748b;
}

.hero-main {
  margin-top: 68rpx;
}

.hero-title {
  display: block;
  font-size: 64rpx;
  font-weight: 900;
  color: #0f172a;
  line-height: 1.25;
  letter-spacing: 2rpx;
}

.hero-sub {
  display: block;
  font-size: 26rpx;
  color: #64748b;
  margin-top: 22rpx;
  line-height: 1.6;
}

.hero-cta {
  margin-top: 48rpx;
  background: linear-gradient(135deg, #2dd4bf 0%, #0ea5e9 100%);
  color: #fff;
  font-size: 32rpx;
  font-weight: 600;
  border-radius: 999rpx;
  padding: 26rpx 0;
  border: none;
  letter-spacing: 2rpx;
  box-shadow: 0 16rpx 36rpx rgba(14, 165, 233, 0.28);

  &::after { border: none; }
}

/* ==================== 通用区块 ==================== */
.section {
  position: relative;
  z-index: 1;
  padding: 40rpx 32rpx 0;
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 24rpx;
}

.section-title {
  font-size: 34rpx;
  font-weight: 700;
  color: #0f172a;
}

.section-more {
  font-size: 26rpx;
  font-weight: 600;
  color: #0ea5a4;
}

/* ==================== 功能卡片（玻璃） ==================== */
.feature-list {
  display: flex;
  flex-direction: column;
  gap: 20rpx;
}

.feature-card {
  display: flex;
  align-items: center;
  padding: 28rpx;
  border-radius: 28rpx;
  background: rgba(255, 255, 255, 0.68);
  backdrop-filter: blur(20px);
  border: 1rpx solid rgba(255, 255, 255, 0.8);
  box-shadow: 0 8rpx 30rpx rgba(15, 23, 42, 0.05);
  transition: transform 0.2s;

  &:active { transform: scale(0.98); }
}

.feature-icon-wrap {
  width: 88rpx;
  height: 88rpx;
  border-radius: 24rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 44rpx;
  margin-right: 24rpx;
  flex-shrink: 0;

  &.teashop { background: rgba(45, 212, 191, 0.18); }
  &.relation { background: rgba(251, 113, 133, 0.18); }
  &.archive { background: rgba(14, 165, 233, 0.16); }
}

.feature-text {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.feature-title {
  font-size: 32rpx;
  font-weight: 700;
  color: #0f172a;
}

.feature-desc {
  font-size: 24rpx;
  color: #64748b;
  margin-top: 8rpx;
}

.feature-arrow {
  font-size: 40rpx;
  color: #cbd5e1;
}

/* ==================== 人格图鉴 ==================== */
.label-scroll {
  white-space: nowrap;
  width: 100%;
}

.label-row {
  display: inline-flex;
  gap: 20rpx;
  padding-bottom: 8rpx;
}

.label-card {
  width: 240rpx;
  padding: 28rpx 24rpx;
  border-radius: 24rpx;
  background: rgba(255, 255, 255, 0.68);
  backdrop-filter: blur(20px);
  border: 1rpx solid rgba(255, 255, 255, 0.8);
  box-shadow: 0 8rpx 24rpx rgba(15, 23, 42, 0.04);
  display: inline-flex;
  flex-direction: column;
}

.label-name {
  font-size: 30rpx;
  font-weight: 700;
  color: #0f766e;
}

.label-desc {
  font-size: 22rpx;
  color: #94a3b8;
  margin-top: 12rpx;
  white-space: normal;
  line-height: 1.5;
}

/* ==================== 开发者模式 ==================== */
.dev-entry {
  position: relative;
  z-index: 1;
  margin: 48rpx 32rpx 0;
  padding: 26rpx 32rpx;
  border-radius: 24rpx;
  background: rgba(255, 255, 255, 0.5);
  border: 1rpx dashed rgba(15, 23, 42, 0.12);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.dev-text {
  font-size: 24rpx;
  color: #94a3b8;
  flex: 1;
}

.dev-arrow {
  font-size: 32rpx;
  color: #cbd5e1;
}

.footer {
  position: relative;
  z-index: 1;
  padding: 48rpx 0 60rpx;
  text-align: center;
}

.footer-text {
  font-size: 22rpx;
  color: #cbd5e1;
}
</style>

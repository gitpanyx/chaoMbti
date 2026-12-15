<!--
  archive.vue - 我的人格档案
  展示当前用户历史测评记录（结果持久化）
-->
<template>
  <view class="archive">
    <!-- 背景光斑 -->
    <view class="blob blob-a"></view>
    <view class="blob blob-b"></view>

    <view class="head">
      <text class="head-title">我的人格档案</text>
      <text class="head-sub">{{ ui.archiveSubtitle }}</text>
    </view>

    <!-- 加载中 -->
    <view v-if="loading" class="state">
      <text class="state-emoji">🍵</text>
      <text class="state-text">正在翻档案...</text>
    </view>

    <!-- 空状态 -->
    <view v-else-if="list.length === 0" class="state">
      <text class="state-emoji">📭</text>
      <text class="state-text">档案还是空的，先去测一测吧</text>
      <button class="cta-btn" @tap="goTest">开始鉴定</button>
    </view>

    <!-- 记录列表 -->
    <view v-else class="record-list">
      <view class="record-card" v-for="item in list" :key="item.id">
        <view class="record-head">
          <text class="record-type">{{ item.label }}</text>
          <text class="record-time">{{ fmtTime(item.created_at) }}</text>
        </view>
        <text class="record-name">{{ item.name }}</text>
        <view class="record-scores">
          <view class="mini-score" v-for="(s, idx) in item.score_details" :key="s.type">
            <text class="mini-rank">#{{ idx + 1 }}</text>
            <text class="mini-name">{{ s.type }}</text>
            <text class="mini-val">{{ s.score }}</text>
          </view>
        </view>
      </view>
    </view>

    <button v-if="list.length > 0" class="cta-btn ghost" @tap="goTest">再测一次</button>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { request } from '@/utils/request.js'
import { ui } from '@/utils/ip.js'

const list = ref([])
const loading = ref(false)

const fmtTime = (t) => {
  if (!t) return ''
  const d = new Date(t)
  if (isNaN(d.getTime())) return String(t).slice(0, 10)
  const mm = (d.getMonth() + 1).toString().padStart(2, '0')
  const dd = d.getDate().toString().padStart(2, '0')
  const hh = d.getHours().toString().padStart(2, '0')
  const mi = d.getMinutes().toString().padStart(2, '0')
  return `${mm}-${dd} ${hh}:${mi}`
}

const fetchList = async () => {
  loading.value = true
  const res = await request('/api/v1/assessment/list', 'GET')
  loading.value = false
  if (res.ok && res.data && res.data.code === 0 && res.data.data.list) {
    list.value = res.data.data.list
  } else if (res.statusCode === 401) {
    uni.showToast({ title: '请先登录', icon: 'none' })
  }
}

const goTest = () => uni.switchTab({ url: '/pages/mbti/mbti' })

onShow(() => {
  fetchList()
})
</script>

<style lang="scss" scoped>
.archive {
  position: relative;
  padding: 32rpx;
  min-height: 100vh;
  overflow: hidden;
  background: linear-gradient(170deg, #eef4f8 0%, #f6f7fb 45%, #fdf1f5 100%);
}

/* 背景光斑 */
.blob {
  position: absolute;
  border-radius: 50%;
  filter: blur(70rpx);
  opacity: 0.5;
  z-index: 0;
  pointer-events: none;
}
.blob-a { width: 400rpx; height: 400rpx; top: -140rpx; right: -120rpx; background: #99f6e4; }
.blob-b { width: 340rpx; height: 340rpx; bottom: 160rpx; left: -150rpx; background: #bae6fd; }

.head {
  position: relative;
  z-index: 1;
  padding: 16rpx 0 32rpx;
}

.head-title {
  display: block;
  font-size: 44rpx;
  font-weight: bold;
  color: #0f172a;
}

.head-sub {
  display: block;
  font-size: 24rpx;
  color: #94a3b8;
  margin-top: 12rpx;
}

/* 状态 */
.state {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 140rpx 0;
}

.state-emoji {
  font-size: 88rpx;
}

.state-text {
  font-size: 28rpx;
  color: #94a3b8;
  margin-top: 24rpx;
}

.cta-btn {
  position: relative;
  z-index: 1;
  margin-top: 40rpx;
  background: linear-gradient(135deg, #2dd4bf, #0ea5e9);
  color: #fff;
  font-size: 30rpx;
  border-radius: 999rpx;
  padding: 22rpx 72rpx;
  border: none;
  box-shadow: 0 10rpx 24rpx rgba(14, 165, 233, 0.24);

  &.ghost {
    background: rgba(255, 255, 255, 0.8);
    color: #0f766e;
    border: 2rpx solid rgba(14, 165, 164, 0.3);
    box-shadow: none;
    margin: 40rpx auto 0;
    display: block;
    width: 320rpx;
  }
}

/* 记录卡片 */
.record-list {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  gap: 24rpx;
}

.record-card {
  background: rgba(255, 255, 255, 0.72);
  backdrop-filter: blur(20px);
  border: 1rpx solid rgba(255, 255, 255, 0.85);
  border-radius: 28rpx;
  padding: 32rpx;
  box-shadow: 0 12rpx 40rpx rgba(15, 23, 42, 0.06);
}

.record-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
}

.record-type {
  font-size: 40rpx;
  font-weight: 900;
  color: #0ea5a4;
  letter-spacing: 2rpx;
}

.record-time {
  font-size: 22rpx;
  color: #cbd5e1;
}

.record-name {
  display: block;
  font-size: 24rpx;
  color: #94a3b8;
  margin-top: 8rpx;
}

.record-scores {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
  margin-top: 24rpx;
  padding-top: 24rpx;
  border-top: 2rpx dashed rgba(15, 23, 42, 0.08);
}

.mini-score {
  display: flex;
  align-items: center;
  background: rgba(204, 251, 241, 0.5);
  border-radius: 14rpx;
  padding: 8rpx 18rpx;
}

.mini-rank {
  font-size: 20rpx;
  color: #0ea5e9;
  font-weight: bold;
  margin-right: 10rpx;
}

.mini-name {
  font-size: 24rpx;
  color: #475569;
  margin-right: 12rpx;
}

.mini-val {
  font-size: 24rpx;
  color: #0f766e;
  font-weight: bold;
}
</style>

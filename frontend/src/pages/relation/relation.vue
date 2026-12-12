<!--
  relation.vue - 人格合盘
  选择两个人格，计算契合度并给出潮汕式点评，支持记录历史
-->
<template>
  <view class="relation">
    <!-- 背景光斑 -->
    <view class="blob blob-a"></view>
    <view class="blob blob-b"></view>

    <view class="head">
      <text class="head-title">人格合盘</text>
      <text class="head-sub">选两个人格，看看你俩合不合得来</text>
    </view>

    <!-- 选择区 -->
    <view class="pick-card">
      <view class="pick-side">
        <text class="pick-role">我</text>
        <picker mode="selector" :range="labelNames" @change="onPickMine">
          <view class="pick-value">{{ myLabel || '请选择' }}</view>
        </picker>
      </view>
      <text class="heart">❤</text>
      <view class="pick-side">
        <text class="pick-role">TA</text>
        <picker mode="selector" :range="labelNames" @change="onPickPartner">
          <view class="pick-value">{{ partnerLabel || '请选择' }}</view>
        </picker>
      </view>
    </view>

    <button class="combo-btn" :disabled="!myLabel || !partnerLabel || loading" @tap="combo">
      {{ loading ? '合盘中...' : '开始合盘' }}
    </button>

    <!-- 结果 -->
    <view v-if="result" class="result-card">
      <text class="result-score">{{ result.score }}</text>
      <text class="result-score-label">契合度（满分 100）</text>
      <text class="result-title">{{ result.title }}</text>
      <text class="result-comment">{{ result.comment }}</text>
      <view class="result-pair">
        <text>{{ result.my_name }}</text>
        <text class="pair-x">×</text>
        <text>{{ result.partner_name }}</text>
      </view>
    </view>

    <!-- 历史记录 -->
    <view v-if="history.length > 0" class="history">
      <text class="history-title">合盘记录</text>
      <view class="history-item" v-for="item in history" :key="item.id">
        <text class="hi-pair">{{ item.my_label }} × {{ item.partner_label }}</text>
        <text class="hi-score">{{ item.score }}</text>
        <text class="hi-title">{{ item.title }}</text>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { request } from '@/utils/request.js'

const labels = ref([])
const labelNames = ref([])
const myLabel = ref('')
const partnerLabel = ref('')
const loading = ref(false)
const result = ref(null)
const history = ref([])

const loadLabels = async () => {
  const res = await request('/api/v1/personality/labels', 'GET')
  if (res.ok && res.data && res.data.code === 0 && res.data.data.list) {
    labels.value = res.data.data.list
    labelNames.value = res.data.data.list.map(i => i.key)
  }
}

// 默认用「我」最近一次鉴定结果
const loadMyLatest = async () => {
  const res = await request('/api/v1/assessment/list', 'GET')
  if (res.ok && res.data && res.data.code === 0 && res.data.data.list && res.data.data.list.length > 0) {
    myLabel.value = res.data.data.list[0].label
  }
}

const loadHistory = async () => {
  const res = await request('/api/v1/relation/list', 'GET')
  if (res.ok && res.data && res.data.code === 0 && res.data.data.list) {
    history.value = res.data.data.list
  }
}

const onPickMine = (e) => { myLabel.value = labelNames.value[e.detail.value] }
const onPickPartner = (e) => { partnerLabel.value = labelNames.value[e.detail.value] }

const combo = async () => {
  loading.value = true
  const res = await request('/api/v1/relation', 'POST', {
    my_label: myLabel.value,
    partner_label: partnerLabel.value
  })
  loading.value = false

  if (res.ok && res.data && res.data.code === 0) {
    result.value = res.data.data
    loadHistory()
  } else if (res.statusCode === 401) {
    uni.showToast({ title: '请先登录', icon: 'none' })
  } else {
    uni.showToast({ title: '合盘失败，稍后再试', icon: 'none' })
  }
}

onShow(() => {
  loadLabels()
  loadMyLatest()
  loadHistory()
})
</script>

<style lang="scss" scoped>
.relation {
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
.blob-b { width: 340rpx; height: 340rpx; bottom: 160rpx; left: -150rpx; background: #fbcfe8; }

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

/* 选择区 */
.pick-card {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  background: rgba(255, 255, 255, 0.72);
  backdrop-filter: blur(20px);
  border: 1rpx solid rgba(255, 255, 255, 0.85);
  border-radius: 28rpx;
  padding: 40rpx 24rpx;
  box-shadow: 0 12rpx 40rpx rgba(15, 23, 42, 0.06);
}

.pick-side {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.pick-role {
  font-size: 24rpx;
  color: #94a3b8;
  margin-bottom: 16rpx;
}

.pick-value {
  font-size: 32rpx;
  font-weight: bold;
  color: #0f766e;
  padding: 16rpx 32rpx;
  background: rgba(204, 251, 241, 0.6);
  border-radius: 18rpx;
  min-width: 160rpx;
  text-align: center;
}

.heart {
  font-size: 40rpx;
  color: #fb7185;
  padding: 0 12rpx;
}

.combo-btn {
  position: relative;
  z-index: 1;
  margin-top: 40rpx;
  background: linear-gradient(135deg, #fb7185, #f472b6);
  color: #fff;
  font-size: 32rpx;
  font-weight: bold;
  border-radius: 999rpx;
  padding: 26rpx 0;
  border: none;
  box-shadow: 0 12rpx 28rpx rgba(244, 114, 182, 0.28);

  &[disabled] {
    opacity: 0.5;
    box-shadow: none;
  }
}

/* 结果 */
.result-card {
  position: relative;
  z-index: 1;
  margin-top: 40rpx;
  background: linear-gradient(160deg, #fb7185 0%, #f472b6 100%);
  border-radius: 32rpx;
  padding: 48rpx 36rpx;
  text-align: center;
  color: #fff;
  box-shadow: 0 16rpx 40rpx rgba(244, 114, 182, 0.24);
}

.result-score {
  display: block;
  font-size: 112rpx;
  font-weight: 900;
  line-height: 1;
  text-shadow: 0 4rpx 16rpx rgba(0, 0, 0, 0.15);
}

.result-score-label {
  display: block;
  font-size: 22rpx;
  opacity: 0.85;
  margin-top: 8rpx;
}

.result-title {
  display: block;
  font-size: 40rpx;
  font-weight: bold;
  margin-top: 32rpx;
}

.result-comment {
  display: block;
  font-size: 28rpx;
  line-height: 1.7;
  margin-top: 20rpx;
  opacity: 0.95;
}

.result-pair {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 20rpx;
  margin-top: 32rpx;
  padding-top: 28rpx;
  border-top: 1rpx solid rgba(255, 255, 255, 0.3);
  font-size: 28rpx;
}

.pair-x {
  font-size: 24rpx;
  opacity: 0.7;
}

/* 历史 */
.history {
  position: relative;
  z-index: 1;
  margin-top: 48rpx;
}

.history-title {
  display: block;
  font-size: 30rpx;
  font-weight: bold;
  color: #0f172a;
  margin-bottom: 20rpx;
}

.history-item {
  display: flex;
  align-items: center;
  background: rgba(255, 255, 255, 0.72);
  backdrop-filter: blur(20px);
  border: 1rpx solid rgba(255, 255, 255, 0.85);
  border-radius: 20rpx;
  padding: 24rpx 28rpx;
  margin-bottom: 16rpx;
  box-shadow: 0 8rpx 24rpx rgba(15, 23, 42, 0.05);
}

.hi-pair {
  font-size: 28rpx;
  color: #1e293b;
  flex: 1;
}

.hi-score {
  font-size: 32rpx;
  font-weight: bold;
  color: #fb7185;
  margin-right: 20rpx;
}

.hi-title {
  font-size: 22rpx;
  color: #94a3b8;
}
</style>

<!--
  projects.vue - 项目列表页
  展示个人分支小项目，目前包含"潮汕人格鉴定"
-->
<template>
  <view class="projects-container">
    <view class="header-section">
      <text class="page-title">我的项目</text>
      <text class="page-desc">个人分支小项目的聚集地</text>
    </view>

    <view class="project-list">
      <view class="project-card" @tap="goMbti">
        <view class="card-icon-wrap">
          <text class="card-icon">🧠</text>
        </view>
        <view class="card-info">
          <text class="card-name">潮汕人格鉴定</text>
          <text class="card-desc">10种潮汕方言性格，毒舌吐槽你的灵魂</text>
        </view>
        <text class="card-arrow">›</text>
      </view>

      <view class="project-card project-card-empty">
        <view class="card-icon-wrap">
          <text class="card-icon">📦</text>
        </view>
        <view class="card-info">
          <text class="card-name">更多项目即将上线</text>
          <text class="card-desc">敬请期待...</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup>
/** 跳转潮汕人格鉴定页面 */
const goMbti = () => {
  uni.switchTab({ url: '/pages/mbti/mbti' })
}
</script>

<style lang="scss" scoped>
.projects-container {
  padding: 32rpx;
  min-height: 100vh;
  background: #f5f6fa;
  transform: translateZ(0);
}

.header-section {
  padding: 24rpx 0 32rpx;
}

.page-title {
  font-size: 44rpx;
  font-weight: bold;
  color: #333;
  display: block;
}

.page-desc {
  font-size: 26rpx;
  color: #999;
  margin-top: 12rpx;
  display: block;
}

.project-list {
  display: flex;
  flex-direction: column;
  gap: 20rpx;
}

.project-card {
  display: flex;
  align-items: center;
  background: #fff;
  border-radius: 16rpx;
  padding: 28rpx;
  box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.04);
}

.project-card-empty {
  opacity: 0.5;
}

.card-icon-wrap {
  width: 80rpx;
  height: 80rpx;
  border-radius: 20rpx;
  background: linear-gradient(135deg, #f0fdfa 0%, #ccfbf1 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 24rpx;
  flex-shrink: 0;
}

.card-icon {
  font-size: 40rpx;
}

.card-info {
  flex: 1;
  min-width: 0;
}

.card-name {
  font-size: 30rpx;
  font-weight: 600;
  color: #333;
  display: block;
}

.card-desc {
  font-size: 24rpx;
  color: #999;
  margin-top: 6rpx;
  display: block;
}

.card-arrow {
  font-size: 36rpx;
  color: #ccc;
  margin-left: 16rpx;
  flex-shrink: 0;
}
</style>

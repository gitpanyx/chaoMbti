<!-- ComingSoonModule.vue - 未开发模块占位（开发中提示） -->
<template>
  <view class="soon">
    <text class="icon">🛠</text>
    <text class="title">该模块正在开发中</text>
    <text class="desc">功能即将上线，敬请期待</text>
  </view>
</template>

<script setup></script>

<style scoped>
.soon { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 12px; min-height: 320px; background: #fff; border-radius: 10px; }
.icon { font-size: 40px; }
.title { font-size: 18px; font-weight: 600; color: #0f172a; }
.desc { font-size: 13px; color: #94a3b8; }
</style>

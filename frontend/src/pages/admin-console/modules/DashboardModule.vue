<!-- DashboardModule.vue - 概览量化统计 -->
<template>
  <view class="grid">
    <view class="card" v-for="c in cards" :key="c.label">
      <text class="label">{{ c.label }}</text>
      <text class="value">{{ c.value }}</text>
    </view>

    <view class="panel">
      <text class="panel-title">近 7 天新增用户</text>
      <view class="bar-row" v-for="d in growth" :key="d.date">
        <text class="bar-date">{{ d.date }}</text>
        <view class="bar"><view class="bar-in" :style="{ width: barW(d.count) }"></view></view>
        <text class="bar-num">{{ d.count }}</text>
      </view>
      <text class="empty" v-if="!growth.length">暂无数据</text>
    </view>
  </view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { adminRequest } from '@/utils/adminRequest.js'

const data = ref({})
const growth = ref([])

const cards = computed(() => [
  { label: '用户总数', value: data.value.total_users ?? '-' },
  { label: '今日新增', value: data.value.today_users ?? '-' },
  { label: '测评总数', value: data.value.total_assessments ?? '-' },
  { label: '合盘总数', value: data.value.total_relations ?? '-' },
  { label: 'AI 调用次数', value: data.value.ai?.requests ?? '-' },
  { label: 'AI 预估花费(¥)', value: Number(data.value.ai?.cost_yuan || 0).toFixed(4) },
])

const maxCount = computed(() => Math.max(1, ...growth.value.map((d) => d.count)))
function barW(n) {
  return `${Math.round((n / maxCount.value) * 100)}%`
}

async function load() {
  const res = await adminRequest('/api/v1/admin/dashboard')
  if (res.code === 0) {
    data.value = res.data
    growth.value = res.data.user_growth_7d || []
  }
}
load()
</script>

<style scoped>
.grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 16px; }
.card { background: #fff; border-radius: 10px; padding: 20px; display: flex; flex-direction: column; gap: 8px; }
.label { font-size: 13px; color: #64748b; }
.value { font-size: 26px; font-weight: 600; color: #0f172a; }
.panel { grid-column: 1 / -1; background: #fff; border-radius: 10px; padding: 20px; }
.panel-title { font-size: 15px; font-weight: 600; color: #0f172a; display: block; margin-bottom: 16px; }
.bar-row { display: flex; align-items: center; gap: 12px; margin-bottom: 10px; }
.bar-date { width: 100px; font-size: 13px; color: #64748b; }
.bar { flex: 1; height: 14px; background: #f1f5f9; border-radius: 7px; overflow: hidden; }
.bar-in { height: 100%; background: #0ea5a4; }
.bar-num { width: 48px; text-align: right; font-size: 13px; color: #334155; }
.empty { font-size: 13px; color: #94a3b8; }
</style>

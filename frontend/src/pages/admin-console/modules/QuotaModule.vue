<!-- QuotaModule.vue - 额度策略：在线配置 AI 每日预算 / 降级 / 限流 -->
<template>
  <view class="mod">
    <!-- 今日用量概览 -->
    <view class="cards">
      <view class="card">
        <text class="k">今日花费</text>
        <text class="v">¥{{ Number(usage.cost_yuan || 0).toFixed(4) }}</text>
        <text class="s">预算 ¥{{ Number(policy.daily_budget_yuan || 0).toFixed(2) }} / 身份·日</text>
      </view>
      <view class="card">
        <text class="k">今日请求数</text>
        <text class="v">{{ usage.requests || 0 }}</text>
        <text class="s">Token {{ compact(usage.tokens) }}</text>
      </view>
      <view class="card">
        <text class="k">活跃身份</text>
        <text class="v">{{ usage.identities || 0 }}</text>
        <text class="s">{{ overview.today || '' }}</text>
      </view>
    </view>

    <!-- 进度条：单身份预算口径下的今日花费占比（提示用） -->
    <view class="bar-wrap">
      <view class="bar">
        <view class="bar-fill" :style="{ width: ratioPct + '%' }" :class="{ warn: ratioPct >= 80 }"></view>
      </view>
      <text class="bar-tip">今日总花费 / 单身份预算 = {{ ratioPct }}%（跨身份合计，仅供参考）</text>
    </view>

    <!-- 策略表单 -->
    <view class="panel">
      <text class="p-title">额度策略</text>
      <text class="p-desc">保存后对后续 AI 请求立即生效；预算为 0 表示不限制，降级比例 0~1，限流 0 表示不限制。</text>

      <view class="grid">
        <view class="field">
          <text class="f-label">每身份每日预算（元）</text>
          <input class="f-input" v-model.number="policy.daily_budget_yuan" type="number" placeholder="如 1.0" />
        </view>
        <view class="field">
          <text class="f-label">降级触发比例（0~1）</text>
          <input class="f-input" v-model.number="policy.degrade_ratio" type="number" placeholder="如 0.8" />
        </view>
        <view class="field">
          <text class="f-label">降级后输出上限（token）</text>
          <input class="f-input" v-model.number="policy.degraded_max_tokens" type="number" placeholder="如 256" />
        </view>
        <view class="field">
          <text class="f-label">降级模型（留空则不换模型）</text>
          <input class="f-input" v-model="policy.degrade_model" placeholder="如 deepseek-flash" />
        </view>
        <view class="field">
          <text class="f-label">每分钟请求上限</text>
          <input class="f-input" v-model.number="policy.rate_limit_per_min" type="number" placeholder="如 10" />
        </view>
        <view class="field">
          <text class="f-label">默认模型（只读）</text>
          <input class="f-input" :value="pricing.model" disabled />
        </view>
      </view>

      <view class="d-actions">
        <button class="mini-btn ghost" @tap="loadAll">刷新</button>
        <button class="mini-btn" @tap="save">保存策略</button>
      </view>
      <text class="msg" v-if="msg">{{ msg }}</text>
    </view>

    <!-- 今日消耗 Top -->
    <view class="panel">
      <text class="p-title">今日消耗 Top（按身份）</text>
      <view class="row head">
        <text class="c-name">身份</text>
        <text class="c-num">请求</text>
        <text class="c-num">Token</text>
        <text class="c-num">花费(¥)</text>
      </view>
      <view class="row" v-for="t in top" :key="t.user_key">
        <text class="c-name">{{ t.name }}</text>
        <text class="c-num">{{ t.requests }}</text>
        <text class="c-num">{{ compact(t.total_tokens) }}</text>
        <text class="c-num">{{ Number(t.cost_yuan || 0).toFixed(4) }}</text>
      </view>
      <text class="empty" v-if="!top.length">今日暂无 AI 调用</text>
    </view>
  </view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { adminRequest } from '@/utils/adminRequest.js'

const policy = ref({ daily_budget_yuan: 0, degrade_ratio: 0.8, degraded_max_tokens: 0, degrade_model: '', rate_limit_per_min: 0 })
const pricing = ref({})
const usage = ref({})
const overview = ref({})
const top = ref([])
const msg = ref('')

const ratioPct = computed(() => {
  const r = Number(overview.value.budget_used_ratio || 0)
  return Math.min(100, Math.round(r * 100))
})

function compact(n) {
  const v = Number(n) || 0
  if (v >= 1e6) return (v / 1e6).toFixed(2) + 'M'
  if (v >= 1e3) return (v / 1e3).toFixed(1) + 'k'
  return String(v)
}

async function loadAll() {
  msg.value = ''
  try {
    const [p, o] = await Promise.all([
      adminRequest('/api/v1/admin/quota/policy'),
      adminRequest('/api/v1/admin/quota/overview'),
    ])
    if (p.code === 0) {
      policy.value = p.data?.policy || policy.value
      pricing.value = p.data?.pricing || {}
    }
    if (o.code === 0) {
      usage.value = o.data?.usage || {}
      overview.value = o.data || {}
      top.value = o.data?.top || []
    }
  } catch (e) {
    msg.value = e.message || '加载失败'
  }
}

async function save() {
  msg.value = ''
  const body = {
    daily_budget_yuan: Number(policy.value.daily_budget_yuan) || 0,
    degrade_ratio: Number(policy.value.degrade_ratio),
    degraded_max_tokens: Number(policy.value.degraded_max_tokens) || 0,
    degrade_model: policy.value.degrade_model || '',
    rate_limit_per_min: Number(policy.value.rate_limit_per_min) || 0,
  }
  try {
    const res = await adminRequest('/api/v1/admin/quota/policy', 'PUT', body)
    if (res.code === 0) {
      policy.value = res.data || policy.value
      uni.showToast({ title: '已保存并生效', icon: 'none' })
      loadAll()
    } else {
      msg.value = res.msg || '保存失败'
    }
  } catch (e) {
    msg.value = e.message || '保存失败'
  }
}

loadAll()
</script>

<style scoped>
.mod { background: transparent; }
.cards { display: flex; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
.card { flex: 1; min-width: 180px; background: #fff; border-radius: 10px; padding: 14px 16px; display: flex; flex-direction: column; gap: 4px; }
.k { font-size: 12px; color: #64748b; }
.v { font-size: 22px; font-weight: 700; color: #0f172a; }
.s { font-size: 12px; color: #94a3b8; }
.bar-wrap { margin-bottom: 16px; }
.bar { height: 10px; background: #e2e8f0; border-radius: 6px; overflow: hidden; }
.bar-fill { height: 100%; background: #0ea5a4; border-radius: 6px; transition: width .3s; }
.bar-fill.warn { background: #ef4444; }
.bar-tip { display: block; font-size: 12px; color: #94a3b8; margin-top: 6px; }
.panel { background: #fff; border-radius: 10px; padding: 20px; margin-bottom: 16px; }
.p-title { display: block; font-size: 15px; font-weight: 600; color: #0f172a; margin-bottom: 6px; }
.p-desc { display: block; font-size: 12px; color: #94a3b8; margin-bottom: 16px; }
.grid { display: flex; flex-wrap: wrap; gap: 16px; }
.field { flex: 1; min-width: 220px; }
.f-label { display: block; font-size: 13px; color: #64748b; margin-bottom: 6px; }
.f-input { height: 38px; line-height: 38px; background: #f1f5f9; border-radius: 8px; padding: 0 12px; font-size: 13px; }
.f-input[disabled] { color: #94a3b8; }
.d-actions { display: flex; justify-content: flex-end; gap: 12px; margin-top: 20px; }
.mini-btn { height: 36px; line-height: 36px; font-size: 13px; padding: 0 16px; background: #0ea5a4; color: #fff; border-radius: 8px; margin: 0; }
.mini-btn.ghost { background: #fff; color: #0ea5a4; border: 1px solid #0ea5a4; }
.msg { display: block; text-align: right; color: #ef4444; margin-top: 10px; font-size: 13px; }
.row { display: flex; align-items: center; background: #f8fafc; padding: 10px 14px; border-radius: 8px; margin-bottom: 6px; font-size: 13px; }
.head { background: #e2e8f0; font-weight: 600; }
.c-name { flex: 1; color: #0f172a; }
.c-num { width: 120px; text-align: right; color: #475569; }
.empty { display: block; text-align: center; color: #94a3b8; margin-top: 16px; font-size: 13px; }
</style>

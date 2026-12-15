<!-- RecordsModule.vue - 测评 / 合盘记录查看（全站） -->
<template>
  <view class="mod">
    <!-- 概览 -->
    <view class="cards">
      <view class="card">
        <text class="k">测评总数</text>
        <text class="v">{{ summary.assessment_total || 0 }}</text>
        <text class="s">今日 +{{ summary.assessment_today || 0 }}</text>
      </view>
      <view class="card">
        <text class="k">合盘总数</text>
        <text class="v">{{ summary.relation_total || 0 }}</text>
        <text class="s">今日 +{{ summary.relation_today || 0 }}</text>
      </view>
      <view class="card">
        <text class="k">参与测评人数</text>
        <text class="v">{{ summary.assessment_users || 0 }}</text>
      </view>
      <view class="card">
        <text class="k">平均契合度</text>
        <text class="v">{{ Number(summary.avg_score || 0).toFixed(1) }}</text>
      </view>
    </view>

    <view class="toolbar">
      <view class="tabs">
        <text :class="['tab', tab === 'assess' ? 'tab-on' : '']" @tap="setTab('assess')">测评记录</text>
        <text :class="['tab', tab === 'relation' ? 'tab-on' : '']" @tap="setTab('relation')">合盘记录</text>
      </view>
      <input class="f-input sm" v-model="filterUser" placeholder="用户 ID" />
      <input class="f-input sm" v-model="filterLabel" placeholder="人格标签 key" />
      <button class="mini-btn" @tap="reload">查询</button>
      <button class="mini-btn ghost" @tap="reset">重置</button>
    </view>

    <!-- 测评记录 -->
    <template v-if="tab === 'assess'">
      <view class="row head">
        <text class="c-id">ID</text>
        <text class="c-user">用户</text>
        <text class="c-label">主类型</text>
        <text class="c-label">次类型</text>
        <text class="c-time">时间</text>
        <text class="c-op">操作</text>
      </view>
      <view class="row" v-for="r in assessList" :key="r.id">
        <text class="c-id">{{ r.id }}</text>
        <text class="c-user">{{ r.user_name }}</text>
        <text class="c-label">{{ r.name || r.label }}</text>
        <text class="c-label dim">{{ r.secondary || '-' }}</text>
        <text class="c-time">{{ fmtTime(r.created_at) }}</text>
        <view class="c-op">
          <text class="link" @tap="openDetail(r)">明细</text>
        </view>
      </view>
      <text class="empty" v-if="!assessList.length">暂无测评记录</text>
    </template>

    <!-- 合盘记录 -->
    <template v-else>
      <view class="row head">
        <text class="c-id">ID</text>
        <text class="c-user">用户</text>
        <text class="c-label">我方</text>
        <text class="c-label">对方</text>
        <text class="c-score">契合度</text>
        <text class="c-title">标题</text>
        <text class="c-time">时间</text>
      </view>
      <view class="row" v-for="r in relationList" :key="r.id">
        <text class="c-id">{{ r.id }}</text>
        <text class="c-user">{{ r.user_name }}</text>
        <text class="c-label">{{ r.my_label }}</text>
        <text class="c-label">{{ r.partner_label }}</text>
        <text class="c-score">{{ r.score }}</text>
        <text class="c-title">{{ r.title }}</text>
        <text class="c-time">{{ fmtTime(r.created_at) }}</text>
      </view>
      <text class="empty" v-if="!relationList.length">暂无合盘记录</text>
    </template>

    <!-- 分页 -->
    <view class="pager">
      <button class="mini-btn ghost" :disabled="page <= 1" @tap="prev">上一页</button>
      <text class="p-info">第 {{ page }} 页 / 共 {{ total }} 条</text>
      <button class="mini-btn ghost" :disabled="page * size >= total" @tap="next">下一页</button>
    </view>

    <text class="msg" v-if="msg">{{ msg }}</text>

    <!-- 测评明细 -->
    <view class="mask" v-if="showDetail" @tap="showDetail = false">
      <view class="dialog" @tap.stop>
        <text class="d-title">测评明细 #{{ detail.id }}</text>
        <text class="d-line">用户：{{ detailUserName }}</text>
        <text class="d-line">主类型：{{ detail.name || detail.label }}（{{ detail.label }}）</text>
        <text class="d-line">次类型：{{ detail.secondary || '-' }}</text>
        <text class="d-line">时间：{{ fmtTime(detail.created_at) }}</text>
        <text class="rd-label">各维度得分</text>
        <text class="rd-text mono">{{ pretty(detail.scores) }}</text>
        <text class="rd-label">作答明细</text>
        <text class="rd-text mono">{{ pretty(detail.answers) }}</text>
        <view class="d-actions">
          <button class="mini-btn ghost" @tap="showDetail = false">关闭</button>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { adminRequest } from '@/utils/adminRequest.js'

const tab = ref('assess')
const msg = ref('')
const summary = ref({})
const assessList = ref([])
const relationList = ref([])
const filterUser = ref('')
const filterLabel = ref('')
const page = ref(1)
const size = 20
const total = ref(0)

const showDetail = ref(false)
const detail = ref({})
const detailUserName = ref('')

function fmtTime(t) {
  if (!t) return '-'
  return String(t).replace('T', ' ').slice(0, 19)
}
function pretty(s) {
  if (!s) return '-'
  try {
    return JSON.stringify(JSON.parse(s), null, 2)
  } catch {
    return s
  }
}

async function loadSummary() {
  try {
    const res = await adminRequest('/api/v1/admin/records/summary')
    if (res.code === 0) summary.value = res.data || {}
  } catch (e) {
    msg.value = e.message || '概览加载失败'
  }
}

async function load() {
  msg.value = ''
  const q = `page=${page.value}&size=${size}`
    + (filterUser.value ? `&user_id=${encodeURIComponent(filterUser.value)}` : '')
    + (filterLabel.value ? `&label=${encodeURIComponent(filterLabel.value)}` : '')
  try {
    if (tab.value === 'assess') {
      const res = await adminRequest(`/api/v1/admin/records/assessments?${q}`)
      if (res.code === 0) {
        assessList.value = res.data?.list || []
        total.value = res.data?.total || 0
      }
    } else {
      const res = await adminRequest(`/api/v1/admin/records/relations?${q}`)
      if (res.code === 0) {
        relationList.value = res.data?.list || []
        total.value = res.data?.total || 0
      }
    }
  } catch (e) {
    msg.value = e.message || '加载失败'
  }
}

function setTab(t) {
  tab.value = t
  page.value = 1
  total.value = 0
  load()
}
function reload() {
  page.value = 1
  load()
}
function reset() {
  filterUser.value = ''
  filterLabel.value = ''
  page.value = 1
  load()
}
function prev() {
  if (page.value > 1) {
    page.value--
    load()
  }
}
function next() {
  if (page.value * size < total.value) {
    page.value++
    load()
  }
}

async function openDetail(r) {
  detail.value = r
  detailUserName.value = r.user_name
  showDetail.value = true
  try {
    const res = await adminRequest(`/api/v1/admin/records/assessments/${r.id}`)
    if (res.code === 0) {
      detail.value = res.data?.record || r
      detailUserName.value = res.data?.user_name || r.user_name
    }
  } catch (e) {
    // 使用列表行数据兜底
  }
}

loadSummary()
load()
</script>

<style scoped>
.mod { background: transparent; }
.cards { display: flex; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
.card { flex: 1; min-width: 150px; background: #fff; border-radius: 10px; padding: 14px 16px; display: flex; flex-direction: column; gap: 4px; }
.k { font-size: 12px; color: #64748b; }
.v { font-size: 22px; font-weight: 700; color: #0f172a; }
.s { font-size: 12px; color: #16a34a; }
.toolbar { display: flex; align-items: center; gap: 12px; margin-bottom: 12px; flex-wrap: wrap; }
.tabs { display: flex; gap: 8px; }
.tab { font-size: 14px; color: #475569; background: #fff; border-radius: 8px; padding: 8px 20px; }
.tab-on { background: #0ea5a4; color: #fff; }
.mini-btn { height: 36px; line-height: 36px; font-size: 13px; padding: 0 16px; background: #0ea5a4; color: #fff; border-radius: 8px; margin: 0; }
.mini-btn.ghost { background: #fff; color: #0ea5a4; border: 1px solid #0ea5a4; }
.mini-btn[disabled] { background: #cbd5e1; color: #64748b; }
.f-input.sm { width: 160px; height: 36px; line-height: 36px; background: #fff; border-radius: 8px; padding: 0 12px; font-size: 13px; }
.row { display: flex; align-items: center; background: #fff; padding: 12px 16px; border-radius: 8px; margin-bottom: 8px; font-size: 13px; }
.head { background: #e2e8f0; font-weight: 600; }
.c-id { width: 56px; color: #64748b; }
.c-user { flex: 1; color: #0f172a; }
.c-label { width: 130px; color: #475569; }
.c-score { width: 80px; text-align: center; color: #0ea5a4; font-weight: 600; }
.c-title { flex: 1.2; color: #475569; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.c-time { width: 160px; color: #475569; }
.c-op { width: 80px; text-align: right; }
.link { color: #0ea5a4; cursor: pointer; }
.dim { color: #94a3b8; }
.empty { display: block; text-align: center; color: #94a3b8; margin-top: 24px; font-size: 13px; }
.msg { display: block; text-align: center; color: #ef4444; margin-top: 16px; font-size: 13px; }
.pager { display: flex; align-items: center; justify-content: center; gap: 16px; margin-top: 16px; }
.p-info { font-size: 13px; color: #64748b; }
.mask { position: fixed; inset: 0; background: rgba(0,0,0,.4); display: flex; align-items: center; justify-content: center; z-index: 100; }
.dialog { width: 640px; max-height: 86vh; overflow: auto; background: #fff; border-radius: 12px; padding: 24px; }
.d-title { display: block; font-size: 16px; font-weight: 600; margin-bottom: 12px; }
.d-line { display: block; font-size: 13px; color: #334155; margin-bottom: 6px; }
.rd-label { display: block; font-size: 12px; color: #0ea5a4; font-weight: 600; margin: 14px 0 4px; }
.rd-text { display: block; font-size: 12px; color: #334155; white-space: pre-wrap; word-break: break-all; background: #f8fafc; border-radius: 6px; padding: 8px 10px; }
.mono { font-family: Consolas, Monaco, monospace; }
.d-actions { display: flex; justify-content: flex-end; gap: 12px; margin-top: 24px; }
</style>

<!-- UsageModule.vue - AI 观板：成本 / 性能看板（PC，H5 图表基于 echarts） -->
<template>
  <view class="mod">
    <view class="toolbar">
      <view class="tabs">
        <text :class="['tab', tab === 'cost' ? 'tab-on' : '']" @tap="setTab('cost')">成本</text>
        <text :class="['tab', tab === 'perf' ? 'tab-on' : '']" @tap="setTab('perf')">性能</text>
        <text :class="['tab', tab === 'quality' ? 'tab-on' : '']" @tap="setTab('quality')">质量</text>
      </view>
      <view class="ranges" v-if="tab !== 'quality'">
        <text
          v-for="d in ranges"
          :key="d"
          :class="['r-btn', days === d ? 'r-on' : '']"
          @tap="setDays(d)"
        >近{{ d }}天</text>
      </view>
      <button class="mini-btn" @tap="loadAll">刷新</button>
    </view>

    <view class="kpis">
      <view class="kpi" v-for="k in kpis" :key="k.label">
        <text class="k-label">{{ k.label }}</text>
        <text class="k-value">{{ k.value }}</text>
      </view>
    </view>

    <!-- 成本视图 -->
    <view class="charts" v-if="tab === 'cost'">
      <view class="chart-card">
        <text class="chart-title">每日成本趋势（¥）</text>
        <view class="chart" id="ai-cost-trend"></view>
      </view>
      <view class="chart-card">
        <text class="chart-title">场景调用量占比</text>
        <view class="chart" id="ai-scene-pie"></view>
      </view>
      <view class="chart-card">
        <text class="chart-title">场景成本明细</text>
        <view class="row head">
          <text class="c-name">场景</text>
          <text class="c-num">调用次数</text>
          <text class="c-num">Token</text>
          <text class="c-num">花费(¥)</text>
        </view>
        <view class="row" v-for="(it, i) in breakdown" :key="i">
          <text class="c-name">{{ sceneLabel(it.scene) }}</text>
          <text class="c-num">{{ it.calls }}</text>
          <text class="c-num">{{ it.prompt_tokens + it.completion_tokens }}</text>
          <text class="c-num">{{ Number(it.cost_yuan).toFixed(4) }}</text>
        </view>
        <text class="empty" v-if="!breakdown.length">暂无数据</text>
      </view>
    </view>

    <!-- 性能视图 -->
    <view class="charts" v-else-if="tab === 'perf'">
      <view class="chart-card">
        <text class="chart-title">端到端耗时分布</text>
        <view class="chart" id="ai-latency-bar"></view>
      </view>
      <view class="chart-card">
        <text class="chart-title">首字延迟分布（流式）</text>
        <view class="chart" id="ai-ttft-bar"></view>
      </view>
      <view class="chart-card">
        <text class="chart-title">每日平均耗时趋势（ms）</text>
        <view class="chart" id="ai-perf-trend"></view>
      </view>
    </view>

    <!-- 质量视图（评测集 harness：规则全量 + 抽样裁判） -->
    <template v-else>
      <view class="chart-card">
        <text class="chart-title">今日评测花费（含省 token 抽样策略）</text>
        <view class="q-budget" :class="{ 'q-budget-warn': quality.budget_exceeded }">
          <text class="q-amount">¥{{ Number(quality.daily_spent || 0).toFixed(4) }}</text>
          <text class="q-cap">/ 上限 ¥{{ Number(quality.daily_limit || 0).toFixed(2) }}</text>
        </view>
        <text class="q-line q-warn" v-if="quality.budget_exceeded">已达当日上限，已停止抽样跑批</text>
        <view class="q-note" v-if="quality.has_data">
          <text class="q-line">
            最近批次 #{{ quality.latest.id }}：全量 {{ quality.coverage.total }} 条用例中，规则通过 {{ quality.coverage.pool }} 条，
            仅对其中 {{ quality.coverage.sampled }} 条（{{ pct(quality.coverage.ratio) }}）送 LLM 裁判。
          </text>
          <text class="q-line">生成模型 {{ quality.latest.model }}；裁判模型 {{ quality.latest.judge_model }}（更省 token）。</text>
          <text class="q-line">
            生成花费 ¥{{ Number(quality.latest.gen_cost_yuan || 0).toFixed(6) }}；
            裁判花费 ¥{{ Number(quality.latest.judge_cost_yuan || 0).toFixed(6) }}。
          </text>
          <text class="q-line q-dim">
            口径：正确率 = 规则通过数 × 抽样通过率 / 全量；幻觉率 =（禁止词命中 + 规则通过数 × 抽样幻觉率）/ 全量。
          </text>
        </view>
        <text class="empty" v-else>暂无评测数据，请先在「AI 评测台」发起跑批</text>
      </view>
      <view class="charts">
        <view class="chart-card">
          <text class="chart-title">规则 vs 裁判 分布（最近批次）</text>
          <view class="chart" id="ai-quality-pie"></view>
        </view>
        <view class="chart-card">
          <text class="chart-title">正确率 / 幻觉率趋势（%）</text>
          <view class="chart" id="ai-quality-trend"></view>
        </view>
      </view>
    </template>

    <view class="chart-card" v-if="tab !== 'quality'">
      <text class="chart-title">最近调用明细</text>
      <view class="row head">
        <text class="c-name">时间</text>
        <text class="c-name">使用者</text>
        <text class="c-scene">场景</text>
        <text class="c-num">状态</text>
        <text class="c-num">Token</text>
        <text class="c-num">耗时(ms)</text>
        <text class="c-num">首字(ms)</text>
        <text class="c-num">花费(¥)</text>
      </view>
      <view class="row" v-for="it in calls" :key="it.id">
        <text class="c-name">{{ fmtTime(it.created_at) }}</text>
        <text class="c-name">{{ it.name }}</text>
        <text class="c-scene">{{ sceneLabel(it.scene) }}</text>
        <text :class="['c-num', it.status === 'ok' ? '' : 'err']">{{ statusLabel(it.status) }}</text>
        <text class="c-num">{{ it.prompt_tokens + it.completion_tokens }}</text>
        <text class="c-num">{{ it.latency_ms }}</text>
        <text class="c-num">{{ it.ttft_ms || '-' }}</text>
        <text class="c-num">{{ Number(it.cost_yuan).toFixed(4) }}</text>
      </view>
      <text class="empty" v-if="!calls.length">暂无调用记录</text>
    </view>

    <text class="msg" v-if="msg">{{ msg }}</text>
  </view>
</template>

<script setup>
import { ref, computed, nextTick, onMounted, onBeforeUnmount } from 'vue'
import { adminRequest } from '@/utils/adminRequest.js'

// #ifdef H5
import * as echarts from 'echarts'
// #endif

const ranges = [7, 14, 30]

const tab = ref('cost')
const days = ref(7)
const msg = ref('')

const overview = ref({})
const trend = ref([])
const breakdown = ref([])
const latency = ref([])
const ttft = ref([])
const calls = ref([])
const quality = ref({})

const SCENE_LABELS = { chat: '通用对话', personality_label: '人格解读', personality_topic: '话题对话' }
const STATUS_LABELS = { ok: '成功', error: '失败', rate_limited: '限流' }
function sceneLabel(s) {
  return SCENE_LABELS[s] || s || '-'
}
function statusLabel(s) {
  return STATUS_LABELS[s] || s || '-'
}
function fmtTime(t) {
  if (!t) return '-'
  return String(t).replace('T', ' ').slice(0, 19)
}
function pct(r) {
  return `${Math.round((Number(r) || 0) * 100)}%`
}

const kpis = computed(() => {
  if (tab.value === 'cost') {
    return [
      { label: '总调用次数', value: overview.value.total_calls ?? 0 },
      { label: '成功率', value: `${overview.value.success_rate ?? 0}%` },
      { label: '总 Token', value: overview.value.total_tokens ?? 0 },
      { label: '预估花费(¥)', value: Number(overview.value.cost_yuan || 0).toFixed(4) },
    ]
  }
  if (tab.value === 'perf') {
    return [
      { label: '平均耗时(ms)', value: overview.value.avg_latency_ms ?? 0 },
      { label: 'P95 耗时(ms)', value: overview.value.p95_latency_ms ?? 0 },
      { label: '平均首字延迟(ms)', value: overview.value.avg_ttft_ms ?? 0 },
      { label: '失败次数', value: overview.value.error_calls ?? 0 },
    ]
  }
  const l = quality.value.latest || {}
  const c = quality.value.coverage || {}
  return [
    { label: '最近正确率', value: `${l.accuracy ?? 0}%` },
    { label: '最近幻觉率', value: `${l.hallucination_rate ?? 0}%` },
    { label: '最近批次抽查', value: `${c.sampled ?? 0} / ${c.pool ?? 0}` },
    { label: '抽样比例', value: pct(c.ratio) },
  ]
})

// ---- echarts 实例管理（仅 H5） ----
const chartInsts = {}

function initChart(id, option) {
  // #ifdef H5
  const el = typeof document !== 'undefined' ? document.getElementById(id) : null
  if (!el) return
  let inst = chartInsts[id]
  if (inst && inst.getDom() !== el) {
    inst.dispose()
    inst = null
  }
  if (!inst) {
    inst = echarts.init(el)
    chartInsts[id] = inst
  }
  inst.setOption(option, true)
  inst.resize()
  // #endif
}

function resizeAll() {
  // #ifdef H5
  Object.values(chartInsts).forEach((i) => i && i.resize())
  // #endif
}

const chartGrid = { left: 56, right: 24, top: 30, bottom: 30 }

function renderCharts() {
  if (tab.value === 'cost') {
    const dates = trend.value.map((d) => d.date)
    initChart('ai-cost-trend', {
      tooltip: { trigger: 'axis' },
      grid: chartGrid,
      xAxis: { type: 'category', data: dates },
      yAxis: { type: 'value' },
      series: [
        {
          name: '成本(¥)',
          type: 'line',
          smooth: true,
          areaStyle: {},
          itemStyle: { color: '#0ea5a4' },
          data: trend.value.map((d) => Number(d.cost_yuan || 0).toFixed(4)),
        },
      ],
    })
    initChart('ai-scene-pie', {
      tooltip: { trigger: 'item', formatter: '{b}: {c} 次 ({d}%)' },
      legend: { bottom: 0 },
      series: [
        {
          type: 'pie',
          radius: ['40%', '65%'],
          data: breakdown.value.map((r) => ({ name: sceneLabel(r.scene), value: r.calls })),
        },
      ],
    })
  } else if (tab.value === 'perf') {
    initChart('ai-latency-bar', {
      tooltip: { trigger: 'axis' },
      grid: chartGrid,
      xAxis: { type: 'category', data: latency.value.map((b) => b.label) },
      yAxis: { type: 'value' },
      series: [{ type: 'bar', name: '调用次数', itemStyle: { color: '#0ea5a4' }, data: latency.value.map((b) => b.count) }],
    })
    initChart('ai-ttft-bar', {
      tooltip: { trigger: 'axis' },
      grid: chartGrid,
      xAxis: { type: 'category', data: ttft.value.map((b) => b.label) },
      yAxis: { type: 'value' },
      series: [{ type: 'bar', name: '调用次数', itemStyle: { color: '#f59e0b' }, data: ttft.value.map((b) => b.count) }],
    })
    initChart('ai-perf-trend', {
      tooltip: { trigger: 'axis' },
      legend: { top: 0 },
      grid: { left: 56, right: 24, top: 44, bottom: 30 },
      xAxis: { type: 'category', data: trend.value.map((d) => d.date) },
      yAxis: { type: 'value' },
      series: [
        { name: '平均耗时', type: 'line', smooth: true, itemStyle: { color: '#0ea5a4' }, data: trend.value.map((d) => Math.round(d.avg_latency_ms || 0)) },
        { name: '平均首字延迟', type: 'line', smooth: true, itemStyle: { color: '#f59e0b' }, data: trend.value.map((d) => Math.round(d.avg_ttft_ms || 0)) },
      ],
    })
  } else {
    // 质量视图：规则 vs 裁判分布 + 正确率/幻觉率趋势
    const rv = quality.value.rule_vs_judge || {}
    initChart('ai-quality-pie', {
      tooltip: { trigger: 'item', formatter: '{b}: {c} 条 ({d}%)' },
      legend: { bottom: 0 },
      series: [
        {
          type: 'pie',
          radius: ['40%', '65%'],
          data: [
            { name: '规则通过', value: rv.rule_passed || 0, itemStyle: { color: '#0ea5a4' } },
            { name: '规则失败', value: rv.rule_failed || 0, itemStyle: { color: '#ef4444' } },
            { name: '裁判通过', value: rv.judge_passed || 0, itemStyle: { color: '#22c55e' } },
            { name: '裁判失败', value: rv.judge_failed || 0, itemStyle: { color: '#f59e0b' } },
          ],
        },
      ],
    })
    const qt = quality.value.trend || []
    initChart('ai-quality-trend', {
      tooltip: { trigger: 'axis' },
      legend: { top: 0 },
      grid: { left: 56, right: 24, top: 44, bottom: 30 },
      xAxis: { type: 'category', data: qt.map((d) => d.date) },
      yAxis: { type: 'value', max: 100 },
      series: [
        { name: '正确率', type: 'line', smooth: true, itemStyle: { color: '#0ea5a4' }, data: qt.map((d) => d.accuracy) },
        { name: '幻觉率', type: 'line', smooth: true, itemStyle: { color: '#ef4444' }, data: qt.map((d) => d.hallucination_rate) },
      ],
    })
  }
}

function setTab(t) {
  tab.value = t
  nextTick(renderCharts)
}
function setDays(d) {
  days.value = d
  loadAll()
}

async function loadAll() {
  msg.value = ''
  const q = `?days=${days.value}`
  try {
    const [ov, tr, bd, lt, cl, ql] = await Promise.all([
      adminRequest(`/api/v1/admin/metrics/overview${q}`),
      adminRequest(`/api/v1/admin/metrics/trend${q}`),
      adminRequest(`/api/v1/admin/metrics/cost-breakdown${q}`),
      adminRequest(`/api/v1/admin/metrics/latency${q}`),
      adminRequest(`/api/v1/admin/metrics/calls${q}&size=10`),
      adminRequest('/api/v1/admin/metrics/quality'),
    ])
    if (ov.code === 0) overview.value = ov.data
    if (tr.code === 0) trend.value = tr.data || []
    if (bd.code === 0) breakdown.value = bd.data || []
    if (lt.code === 0) {
      latency.value = lt.data?.latency || []
      ttft.value = lt.data?.ttft || []
    }
    if (cl.code === 0) calls.value = cl.data?.list || []
    if (ql.code === 0) quality.value = ql.data || {}
    await nextTick()
    renderCharts()
  } catch (e) {
    msg.value = e.message || '加载失败'
  }
}

onMounted(() => {
  loadAll()
  // #ifdef H5
  if (typeof window !== 'undefined') window.addEventListener('resize', resizeAll)
  // #endif
})

onBeforeUnmount(() => {
  // #ifdef H5
  if (typeof window !== 'undefined') window.removeEventListener('resize', resizeAll)
  Object.values(chartInsts).forEach((i) => i && i.dispose())
  // #endif
})
</script>

<style scoped>
.mod { background: transparent; }
.toolbar { display: flex; align-items: center; gap: 16px; margin-bottom: 20px; }
.tabs { display: flex; gap: 8px; }
.tab { font-size: 14px; color: #475569; background: #fff; border-radius: 8px; padding: 8px 20px; }
.tab-on { background: #0ea5a4; color: #fff; }
.ranges { display: flex; gap: 8px; margin-left: auto; }
.r-btn { font-size: 13px; color: #475569; background: #fff; border-radius: 8px; padding: 8px 14px; }
.r-on { background: #e2e8f0; color: #0f172a; font-weight: 600; }
.mini-btn { height: 36px; line-height: 36px; font-size: 13px; padding: 0 16px; background: #0ea5a4; color: #fff; border-radius: 8px; margin: 0; }
.kpis { display: grid; grid-template-columns: repeat(4, 1fr); gap: 16px; margin-bottom: 20px; }
.kpi { background: #fff; border-radius: 10px; padding: 20px; display: flex; flex-direction: column; gap: 8px; }
.k-label { font-size: 13px; color: #64748b; }
.k-value { font-size: 24px; font-weight: 600; color: #0f172a; }
.charts { display: grid; grid-template-columns: repeat(2, 1fr); gap: 16px; margin-bottom: 16px; }
.chart-card { background: #fff; border-radius: 10px; padding: 20px; margin-bottom: 16px; }
.chart-title { font-size: 15px; font-weight: 600; color: #0f172a; display: block; margin-bottom: 12px; }
.chart { width: 100%; height: 260px; }
.row { display: flex; align-items: center; background: #f8fafc; padding: 10px 12px; border-radius: 8px; margin-bottom: 8px; font-size: 13px; }
.head { background: #e2e8f0; font-weight: 600; }
.c-name { flex: 1.6; color: #334155; }
.c-scene { flex: 1; color: #475569; }
.c-num { flex: 1; text-align: right; color: #475569; }
.err { color: #ef4444; }
.empty, .msg { display: block; text-align: center; color: #94a3b8; margin-top: 24px; font-size: 13px; }
.msg { color: #ef4444; }
.q-budget { display: flex; align-items: baseline; gap: 8px; margin-bottom: 8px; }
.q-amount { font-size: 26px; font-weight: 700; color: #0ea5a4; }
.q-cap { font-size: 13px; color: #94a3b8; }
.q-warn { color: #ef4444; }
.q-budget-warn .q-amount { color: #ef4444; }
.q-note { display: flex; flex-direction: column; gap: 6px; }
.q-line { font-size: 13px; color: #475569; line-height: 1.7; }
.q-dim { color: #94a3b8; }
</style>

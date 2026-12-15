<!-- EvalModule.vue - AI 评测台：用例管理 + 一键跑批 + 批次结果（规则全量 + 抽样裁判） -->
<template>
  <view class="mod">
    <view class="toolbar">
      <view class="tabs">
        <text :class="['tab', tab === 'cases' ? 'tab-on' : '']" @tap="setTab('cases')">用例管理</text>
        <text :class="['tab', tab === 'batches' ? 'tab-on' : '']" @tap="setTab('batches')">跑批记录</text>
      </view>
      <button class="mini-btn" v-if="tab === 'cases'" @tap="openCreate">新建用例</button>
      <button class="mini-btn" v-else :disabled="budget.exceeded" @tap="runBatch">发起跑批</button>
      <button class="mini-btn ghost" @tap="loadAll">刷新</button>
      <text class="tip" v-if="tab === 'cases'">规则断言（关键词/禁止词/长度/JSON）全量执行；仅对规则通过的用例抽样送 LLM 裁判，省 token。</text>
      <text class="tip" v-else>跑批异步执行，可点「刷新」看进度；正确率 / 幻觉率按全量无偏插补口径计算。</text>
    </view>

    <!-- 跑批花费 / 限额：常驻展示，超限时禁用发起跑批 -->
    <view class="budget" :class="{ 'budget-warn': budget.exceeded }">
      <text class="b-line">今日跑批花费：¥{{ Number(budget.daily_spent || 0).toFixed(4) }} / 上限 ¥{{ Number(budget.daily_limit || 0).toFixed(2) }}</text>
      <text class="b-tag" v-if="budget.exceeded">已达上限，已停止抽样跑批</text>
    </view>

    <!-- 用例管理 -->
    <template v-if="tab === 'cases'">
      <view class="row head">
        <text class="c-id">ID</text>
        <text class="c-name">名称</text>
        <text class="c-scene">场景</text>
        <text class="c-input">输入</text>
        <text class="c-kw">期望 / 禁止词</text>
        <text class="c-en">启用</text>
        <text class="c-op">操作</text>
      </view>
      <view class="row" v-for="it in cases" :key="it.id">
        <text class="c-id">{{ it.id }}</text>
        <text class="c-name">{{ it.name }}</text>
        <text class="c-scene">{{ sceneLabel(it.scene) }}</text>
        <text class="c-input">{{ it.input }}</text>
        <text class="c-kw">{{ kwText(it) }}</text>
        <text class="c-en">{{ it.enabled ? '是' : '否' }}</text>
        <view class="c-op">
          <text class="link" @tap="openEdit(it)">编辑</text>
          <text class="link danger" @tap="remove(it)">删除</text>
        </view>
      </view>
      <text class="empty" v-if="!cases.length">暂无用例，点「新建用例」添加</text>
    </template>

    <!-- 跑批记录 -->
    <template v-else>
      <view class="row head">
        <text class="c-id">批次</text>
        <text class="c-name">状态</text>
        <text class="c-time">时间</text>
        <text class="c-num">用例(通过/总)</text>
        <text class="c-num">抽样</text>
        <text class="c-num">正确率</text>
        <text class="c-num">幻觉率</text>
        <text class="c-num">耗时</text>
        <text class="c-num">花费(¥)</text>
        <text class="c-op">操作</text>
      </view>
      <view class="row" v-for="b in batches" :key="b.id">
        <text class="c-id">#{{ b.id }}</text>
        <text :class="['c-name', b.status === 'failed' ? 'err' : '']">{{ statusLabel(b.status) }}</text>
        <text class="c-time">{{ fmtTime(b.created_at) }}</text>
        <text class="c-num">{{ b.rule_passed }} / {{ b.total_cases }}</text>
        <text class="c-num">{{ b.judge_sampled }} ({{ pct(b.sample_ratio) }})</text>
        <text class="c-num">{{ b.status === 'done' ? b.accuracy + '%' : '-' }}</text>
        <text class="c-num">{{ b.status === 'done' ? b.hallucination_rate + '%' : '-' }}</text>
        <text class="c-num">{{ b.duration_ms }}ms</text>
        <text class="c-num">{{ costSum(b) }}</text>
        <view class="c-op">
          <text class="link" @tap="openDetail(b)">详情</text>
        </view>
      </view>
      <text class="empty" v-if="!batches.length">暂无跑批记录，点「发起跑批」开始</text>
    </template>

    <text class="msg" v-if="msg">{{ msg }}</text>

    <!-- 用例表单 -->
    <view class="mask" v-if="showForm" @tap="showForm = false">
      <view class="dialog" @tap.stop>
        <text class="d-title">{{ form.id ? '编辑用例' : '新建用例' }}</text>

        <text class="f-label">用例名称</text>
        <input class="f-input" v-model="form.name" placeholder="如：潮汕美食闲聊" />

        <text class="f-label">生成场景</text>
        <view class="chips">
          <text
            v-for="s in scenes"
            :key="s.key"
            :class="['chip', form.scene === s.key ? 'chip-on' : '']"
            @tap="form.scene = s.key"
          >{{ s.label }}</text>
        </view>

        <text class="f-label" v-if="form.scene !== 'personality_label'">话题 key（如 chat / food）</text>
        <input v-if="form.scene !== 'personality_label'" class="f-input" v-model="form.topic" placeholder="chat" />

        <text class="f-label" v-if="form.scene === 'personality_label'">人格标签 key</text>
        <input v-if="form.scene === 'personality_label'" class="f-input" v-model="form.label" placeholder="如 ongbangkai" />

        <text class="f-label">用户输入</text>
        <textarea class="f-area-sm" v-model="form.input" placeholder="发送给模型的用户问题" />

        <text class="f-label">期望关键词（逗号分隔，需全部命中）</text>
        <input class="f-input" v-model="form.expect_keywords" placeholder="如 潮汕,牛肉丸" />

        <text class="f-label">禁止词（逗号分隔，命中即规则失败 + 幻觉线索）</text>
        <input class="f-input" v-model="form.forbid_keywords" placeholder="如 造假,绝对保证" />

        <view class="f-inline">
          <view class="f-col">
            <text class="f-label">最小字符数</text>
            <input class="f-input" v-model.number="form.min_len" type="number" placeholder="0" />
          </view>
          <view class="f-col">
            <text class="f-label">最大字符数</text>
            <input class="f-input" v-model.number="form.max_len" type="number" placeholder="0" />
          </view>
          <view class="f-col">
            <text class="f-label">要求 JSON</text>
            <view class="chips">
              <text :class="['chip', form.expect_json ? 'chip-on' : '']" @tap="form.expect_json = !form.expect_json">
                {{ form.expect_json ? '是' : '否' }}
              </text>
            </view>
          </view>
          <view class="f-col">
            <text class="f-label">启用</text>
            <view class="chips">
              <text :class="['chip', form.enabled ? 'chip-on' : '']" @tap="form.enabled = !form.enabled">
                {{ form.enabled ? '启用' : '停用' }}
              </text>
            </view>
          </view>
        </view>

        <text class="f-label">参考答案（可选，供裁判对比）</text>
        <textarea class="f-area-sm" v-model="form.ref_answer" placeholder="留空则由裁判基于用户输入判定" />

        <view class="d-actions">
          <button class="mini-btn ghost" @tap="showForm = false">取消</button>
          <button class="mini-btn" @tap="submit">保存</button>
        </view>
      </view>
    </view>

    <!-- 批次详情 -->
    <view class="mask" v-if="showDetail" @tap="closeDetail">
      <view class="dialog wide" @tap.stop>
        <text class="d-title">批次 #{{ detail.id }} 结果</text>
        <view class="sum" v-if="detail.id">
          <text class="s-item">状态：{{ statusLabel(detail.status) }}</text>
          <text class="s-item">用例：{{ detail.rule_passed }} / {{ detail.total_cases }} 规则通过</text>
          <text class="s-item">抽样：{{ detail.judge_sampled }} 条（比例 {{ pct(detail.sample_ratio) }}）</text>
          <text class="s-item">裁判通过：{{ detail.judge_passed }} / {{ detail.judge_sampled }}</text>
          <text class="s-item">正确率：{{ detail.accuracy }}%</text>
          <text class="s-item">幻觉率：{{ detail.hallucination_rate }}%</text>
          <text class="s-item">生成模型：{{ detail.model }}</text>
          <text class="s-item">裁判模型：{{ detail.judge_model }}</text>
          <text class="s-item">生成花费：¥{{ Number(detail.gen_cost_yuan || 0).toFixed(6) }}</text>
          <text class="s-item">裁判花费：¥{{ Number(detail.judge_cost_yuan || 0).toFixed(6) }}</text>
        </view>

        <view class="toolbar sub">
          <text :class="['chip', filter === 'all' ? 'chip-on' : '']" @tap="setFilter('all')">全部</text>
          <text :class="['chip', filter === 'sampled' ? 'chip-on' : '']" @tap="setFilter('sampled')">仅抽样</text>
          <text :class="['chip', filter === 'failed' ? 'chip-on' : '']" @tap="setFilter('failed')">仅失败</text>
        </view>

        <view class="row head">
          <text class="r-name">用例</text>
          <text class="r-flag">规则</text>
          <text class="r-flag">抽样</text>
          <text class="r-flag">裁判分</text>
          <text class="r-flag">最终</text>
          <text class="r-reason">原因</text>
          <text class="r-toggle">数据</text>
        </view>
        <view class="r-wrap" v-for="r in results" :key="r.id">
          <view class="row" @tap="toggleExpand(r.id)">
            <text class="r-name">{{ r.case_name }}</text>
            <text :class="['r-flag', r.rule_passed ? 'ok' : 'err']">{{ r.rule_passed ? '过' : '败' }}</text>
            <text class="r-flag">{{ r.judged ? '是' : '-' }}</text>
            <text class="r-flag">{{ r.judged ? r.judge_score : '-' }}</text>
            <text :class="['r-flag', r.final_passed ? 'ok' : 'err']">{{ r.final_passed ? '过' : '败' }}</text>
            <text class="r-reason">{{ r.judged && r.judge_reason ? r.judge_reason : r.rule_reason || r.err_msg || '-' }}</text>
            <text class="r-toggle link">{{ expandedId === r.id ? '收起' : '展开' }}</text>
          </view>
          <view class="rdetail" v-if="expandedId === r.id">
            <text class="rd-label">用户输入</text>
            <text class="rd-text">{{ r.input || '-' }}</text>
            <text class="rd-label">生成请求（实际发给生成模型：system + user）</text>
            <text class="rd-text mono">{{ r.gen_request || '-' }}</text>
            <text class="rd-label">模型输出</text>
            <text class="rd-text">{{ r.output || r.err_msg || '-' }}</text>
            <template v-if="r.judged">
              <text class="rd-label">裁判请求（实际发给裁判模型）</text>
              <text class="rd-text mono">{{ r.judge_request || '-' }}</text>
              <text class="rd-label">裁判原始返回</text>
              <text class="rd-text mono">{{ r.judge_raw || '-' }}</text>
            </template>
            <text class="rd-dim" v-else>该条未被抽样，未送 LLM 裁判（仅规则断言）。</text>
          </view>
        </view>
        <text class="empty" v-if="!results.length">暂无结果</text>

        <view class="d-actions">
          <button class="mini-btn ghost" @tap="closeDetail">关闭</button>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { adminRequest } from '@/utils/adminRequest.js'

const scenes = [
  { key: 'chat', label: '通用对话' },
  { key: 'personality_topic', label: '话题对话' },
  { key: 'personality_label', label: '人格解读' },
]
const SCENE_LABELS = { chat: '通用对话', personality_topic: '话题对话', personality_label: '人格解读' }
const STATUS_LABELS = { running: '进行中', done: '已完成', failed: '失败' }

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
function costSum(b) {
  return Number((Number(b.gen_cost_yuan || 0) + Number(b.judge_cost_yuan || 0)).toFixed(6))
}
function kwText(it) {
  const e = it.expect_keywords || ''
  const f = it.forbid_keywords || ''
  if (!e && !f) return '-'
  return `期望[${e || '-'}] 禁止[${f || '-'}]`
}

const tab = ref('cases')
const msg = ref('')
const cases = ref([])
const batches = ref([])
const budget = ref({})

const showForm = ref(false)
const form = ref({})

const showDetail = ref(false)
const detail = ref({})
const results = ref([])
const filter = ref('all')
const expandedId = ref(0)

function toggleExpand(id) {
  expandedId.value = expandedId.value === id ? 0 : id
}

function setTab(t) {
  tab.value = t
  loadAll()
}

async function loadAll() {
  msg.value = ''
  try {
    if (tab.value === 'cases') {
      const [c, b] = await Promise.all([
        adminRequest('/api/v1/admin/eval/cases'),
        adminRequest('/api/v1/admin/eval/batches?size=1'),
      ])
      if (c.code === 0) cases.value = c.data || []
      if (b.code === 0) budget.value = b.data?.budget || {}
    } else {
      const res = await adminRequest('/api/v1/admin/eval/batches?size=30')
      if (res.code === 0) {
        batches.value = res.data?.list || []
        budget.value = res.data?.budget || {}
      }
    }
  } catch (e) {
    msg.value = e.message || '加载失败'
  }
}

function openCreate() {
  form.value = { scene: 'chat', topic: 'chat', enabled: true, min_len: 0, max_len: 0, expect_json: false, sort: 0 }
  showForm.value = true
}
function openEdit(it) {
  form.value = { ...it }
  showForm.value = true
}

async function submit() {
  msg.value = ''
  const f = form.value
  if (!f.name || !f.input) {
    msg.value = '用例名称与输入不能为空'
    return
  }
  const body = {
    name: f.name,
    scene: f.scene || 'chat',
    topic: f.topic || '',
    label: f.label || '',
    input: f.input,
    expect_keywords: f.expect_keywords || '',
    forbid_keywords: f.forbid_keywords || '',
    min_len: Number(f.min_len) || 0,
    max_len: Number(f.max_len) || 0,
    expect_json: !!f.expect_json,
    ref_answer: f.ref_answer || '',
    enabled: f.enabled !== false,
    sort: Number(f.sort) || 0,
  }
  try {
    const res = f.id
      ? await adminRequest(`/api/v1/admin/eval/cases/${f.id}`, 'PUT', body)
      : await adminRequest('/api/v1/admin/eval/cases', 'POST', body)
    if (res.code === 0) {
      showForm.value = false
      loadAll()
    } else {
      msg.value = res.msg || '保存失败'
    }
  } catch (e) {
    msg.value = e.message || '保存失败'
  }
}

function remove(it) {
  uni.showModal({
    title: '删除用例',
    content: `确认删除「${it.name}」？`,
    success: async (res) => {
      if (!res.confirm) return
      try {
        const r = await adminRequest(`/api/v1/admin/eval/cases/${it.id}`, 'DELETE')
        if (r.code === 0) loadAll()
        else msg.value = r.msg || '删除失败'
      } catch (e) {
        msg.value = e.message || '删除失败'
      }
    },
  })
}

async function runBatch() {
  msg.value = ''
  try {
    const res = await adminRequest('/api/v1/admin/eval/batches', 'POST', { note: '手动发起' })
    if (res.code === 0) {
      uni.showToast({ title: `已发起批次 #${res.data.batch_id}`, icon: 'none' })
      tab.value = 'batches'
      loadAll()
    } else {
      msg.value = res.msg || '发起失败'
    }
  } catch (e) {
    msg.value = e.message || '发起失败'
  }
}

async function openDetail(b) {
  filter.value = 'all'
  expandedId.value = 0
  detail.value = b
  results.value = []
  showDetail.value = true
  loadDetail(b.id)
}
function closeDetail() {
  showDetail.value = false
}

async function loadDetail(id) {
  const q = filter.value === 'sampled' ? '?only_judged=1' : filter.value === 'failed' ? '?only_failed=1' : ''
  try {
    const [d, r] = await Promise.all([
      adminRequest(`/api/v1/admin/eval/batches/${id}`),
      adminRequest(`/api/v1/admin/eval/batches/${id}/results${q}`),
    ])
    if (d.code === 0) detail.value = d.data
    if (r.code === 0) results.value = r.data?.list || []
  } catch (e) {
    msg.value = e.message || '加载详情失败'
  }
}
function setFilter(f) {
  filter.value = f
  expandedId.value = 0
  loadDetail(detail.value.id)
}

loadAll()
</script>

<style scoped>
.mod { background: transparent; }
.toolbar { display: flex; align-items: center; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
.toolbar.sub { margin: 12px 0; gap: 8px; }
.tabs { display: flex; gap: 8px; }
.tab { font-size: 14px; color: #475569; background: #fff; border-radius: 8px; padding: 8px 20px; }
.tab-on { background: #0ea5a4; color: #fff; }
.tip { font-size: 12px; color: #94a3b8; flex: 1; min-width: 240px; }
.budget { display: flex; align-items: center; gap: 12px; background: #f0fdfa; border: 1px solid #ccfbf1; border-radius: 8px; padding: 10px 16px; margin-bottom: 12px; }
.budget-warn { background: #fef2f2; border-color: #fecaca; }
.b-line { font-size: 13px; color: #334155; }
.b-tag { font-size: 12px; color: #ef4444; font-weight: 600; }
.mini-btn[disabled] { background: #cbd5e1; color: #64748b; }
.mini-btn { height: 36px; line-height: 36px; font-size: 13px; padding: 0 16px; background: #0ea5a4; color: #fff; border-radius: 8px; margin: 0; }
.mini-btn.ghost { background: #fff; color: #0ea5a4; border: 1px solid #0ea5a4; }
.row { display: flex; align-items: center; background: #fff; padding: 12px 16px; border-radius: 8px; margin-bottom: 8px; font-size: 13px; }
.head { background: #e2e8f0; font-weight: 600; }
.c-id { width: 56px; text-align: center; color: #64748b; }
.c-name { flex: 1.2; color: #0f172a; }
.c-scene { width: 90px; color: #475569; }
.c-input { flex: 1.6; color: #475569; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.c-kw { flex: 1.4; color: #64748b; }
.c-en { width: 48px; text-align: center; color: #475569; }
.c-time { width: 150px; color: #475569; }
.c-num { flex: 1; text-align: right; color: #475569; }
.c-op { width: 100px; display: flex; gap: 12px; justify-content: flex-end; }
.link { color: #0ea5a4; cursor: pointer; }
.link.danger { color: #ef4444; }
.ok { color: #16a34a; }
.err { color: #ef4444; }
.empty { display: block; text-align: center; color: #94a3b8; margin-top: 24px; font-size: 13px; }
.msg { display: block; text-align: center; color: #ef4444; margin-top: 16px; font-size: 13px; }
.mask { position: fixed; inset: 0; background: rgba(0,0,0,.4); display: flex; align-items: center; justify-content: center; z-index: 100; }
.dialog { width: 600px; max-height: 86vh; overflow: auto; background: #fff; border-radius: 12px; padding: 24px; }
.dialog.wide { width: 900px; }
.d-title { display: block; font-size: 16px; font-weight: 600; margin-bottom: 16px; }
.f-label { display: block; font-size: 13px; color: #64748b; margin: 12px 0 6px; }
.f-input { height: 38px; line-height: 38px; background: #f1f5f9; border-radius: 8px; padding: 0 12px; font-size: 13px; }
.f-area-sm { width: 100%; height: 70px; background: #f1f5f9; border-radius: 8px; padding: 10px; font-size: 13px; box-sizing: border-box; }
.f-inline { display: flex; gap: 12px; }
.f-col { flex: 1; }
.chips { display: flex; gap: 8px; flex-wrap: wrap; margin-top: 4px; }
.chip { font-size: 13px; color: #475569; background: #f1f5f9; border-radius: 8px; padding: 8px 16px; }
.chip-on { background: #0ea5a4; color: #fff; }
.d-actions { display: flex; justify-content: flex-end; gap: 12px; margin-top: 24px; }
.sum { display: flex; flex-wrap: wrap; gap: 8px 24px; background: #f8fafc; border-radius: 8px; padding: 14px 16px; }
.s-item { font-size: 13px; color: #334155; }
.r-name { flex: 1.2; color: #0f172a; }
.r-flag { width: 60px; text-align: center; color: #475569; }
.r-reason { flex: 2; color: #64748b; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.r-toggle { width: 48px; text-align: right; }
.r-wrap { margin-bottom: 8px; }
.r-wrap .row { margin-bottom: 0; }
.rdetail { background: #f8fafc; border: 1px solid #e2e8f0; border-top: none; border-radius: 0 0 8px 8px; padding: 12px 16px; }
.rd-label { display: block; font-size: 12px; color: #0ea5a4; font-weight: 600; margin: 10px 0 4px; }
.rd-label:first-child { margin-top: 0; }
.rd-text { display: block; font-size: 12px; color: #334155; white-space: pre-wrap; word-break: break-all; background: #fff; border-radius: 6px; padding: 8px 10px; }
.rd-text.mono { font-family: Consolas, Monaco, monospace; color: #0f172a; }
.rd-dim { display: block; font-size: 12px; color: #94a3b8; }
</style>

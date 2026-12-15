<!-- ApisModule.vue - 接口管理：接口定义 CRUD / 启停 / 调试 -->
<template>
  <view class="mod">
    <view class="toolbar">
      <input class="search" v-model="search" placeholder="搜索接口名称 / 路径 / 描述" />
      <button class="mini-btn" @tap="openCreate">新建接口</button>
      <button class="mini-btn ghost" @tap="load">刷新</button>
      <text class="tip">接口保存后立即生效；配置业务逻辑（JS）即可让该路径返回动态结果。</text>
    </view>

    <view class="cats" v-if="categories.length">
      <text :class="['chip', !cat ? 'chip-on' : '']" @tap="cat = ''">全部</text>
      <text v-for="c in categories" :key="c" :class="['chip', cat === c ? 'chip-on' : '']" @tap="cat = c">{{ c }}</text>
    </view>

    <view class="row head">
      <text class="c-m">方法</text>
      <text class="c-name">名称</text>
      <text class="c-path">路径</text>
      <text class="c-cat">分类</text>
      <text class="c-auth">鉴权</text>
      <text class="c-en">启用</text>
      <text class="c-op">操作</text>
    </view>
    <view class="r-wrap" v-for="d in filtered" :key="d.id">
      <view class="row" @tap="toggleDetail(d.id)">
        <text :class="['c-m', 'tag', 'tag-' + d.method.toLowerCase()]">{{ d.method }}</text>
        <text class="c-name">{{ d.name }}</text>
        <text class="c-path mono">{{ d.path }}</text>
        <text class="c-cat">{{ d.category }}</text>
        <text class="c-auth">{{ d.need_auth ? '需' : '免' }}</text>
        <text :class="['c-en', d.enabled ? 'ok' : 'dim']">{{ d.enabled ? '启用' : '停用' }}</text>
        <view class="c-op" @tap.stop>
          <text class="link" @tap="toggle(d)">{{ d.enabled ? '停用' : '启用' }}</text>
          <text class="link" @tap="test(d)">测试</text>
          <text class="link" @tap="openEdit(d)">编辑</text>
          <text class="link danger" @tap="remove(d)">删除</text>
        </view>
      </view>
      <view class="rdetail" v-if="expandedId === d.id">
        <view class="rd-row" v-if="d.description">
          <text class="rd-label">描述</text>
          <text class="rd-text">{{ d.description }}</text>
        </view>
        <view class="rd-row" v-if="jsonLen(d.request_params)">
          <text class="rd-label">请求参数</text>
          <text class="rd-text mono">{{ pretty(d.request_params) }}</text>
        </view>
        <view class="rd-row" v-if="jsonLen(d.response_example)">
          <text class="rd-label">响应示例</text>
          <text class="rd-text mono">{{ pretty(d.response_example) }}</text>
        </view>
        <view class="rd-row" v-if="jsonLen(d.response_fields)">
          <text class="rd-label">响应字段</text>
          <text class="rd-text mono">{{ pretty(d.response_fields) }}</text>
        </view>
        <view class="rd-row" v-if="jsonLen(d.error_responses)">
          <text class="rd-label">错误码说明</text>
          <text class="rd-text mono">{{ pretty(d.error_responses) }}</text>
        </view>
        <view class="rd-row" v-if="d.business_logic">
          <text class="rd-label">业务逻辑 (JS)</text>
          <text class="rd-text mono">{{ d.business_logic }}</text>
        </view>
        <view class="rd-row" v-if="testResult[d.id]">
          <text class="rd-label">测试结果</text>
          <text class="rd-text mono">{{ testResult[d.id] }}</text>
        </view>
      </view>
    </view>
    <text class="empty" v-if="!filtered.length">暂无接口定义</text>

    <text class="msg" v-if="msg">{{ msg }}</text>

    <view class="mask" v-if="showForm" @tap="showForm = false">
      <view class="dialog" @tap.stop>
        <text class="d-title">{{ form.id ? '编辑接口' : '新建接口' }}</text>

        <text class="f-label">接口名称</text>
        <input class="f-input" v-model="form.name" placeholder="如：用户登录" />

        <view class="f-inline">
          <view class="f-col">
            <text class="f-label">请求方法</text>
            <view class="cats">
              <text v-for="m in METHODS" :key="m" :class="['chip', form.method === m ? 'chip-on' : '']" @tap="form.method = m">{{ m }}</text>
            </view>
          </view>
          <view class="f-col">
            <text class="f-label">需要鉴权</text>
            <view class="cats">
              <text :class="['chip', form.need_auth ? 'chip-on' : '']" @tap="form.need_auth = !form.need_auth">{{ form.need_auth ? '是' : '否' }}</text>
            </view>
          </view>
        </view>

        <text class="f-label">接口路径（以 / 开头）</text>
        <input class="f-input" v-model="form.path" placeholder="/api/xxx" />

        <text class="f-label">分类</text>
        <input class="f-input" v-model="form.category" placeholder="如：用户 / 数据 / 管理" />

        <text class="f-label">功能描述</text>
        <textarea class="f-area-sm" v-model="form.description" placeholder="简述接口功能" />

        <text class="f-label">请求参数（JSON 数组）</text>
        <textarea class="f-area-sm mono" v-model="form.request_params" placeholder='[{"name":"id","type":"int","required":true,"desc":"用户ID"}]' />

        <text class="f-label">响应示例（JSON）</text>
        <textarea class="f-area-sm mono" v-model="form.response_example" placeholder='{"code":0,"msg":"ok","data":{}}' />

        <text class="f-label">响应字段说明（JSON 数组）</text>
        <textarea class="f-area-sm mono" v-model="form.response_fields" placeholder='[{"name":"data.id","type":"int","desc":"用户ID"}]' />

        <text class="f-label">错误码说明（JSON 数组）</text>
        <textarea class="f-area-sm mono" v-model="form.error_responses" placeholder='[{"code":400,"msg":"参数错误","cause":"..."}]' />

        <text class="f-label">业务逻辑（JavaScript，可读写 request / response）</text>
        <textarea class="f-area-md mono" v-model="form.business_logic" placeholder="// response.data = { ... }; response.code = 0;" />

        <view class="d-actions">
          <button class="mini-btn ghost" @tap="showForm = false">取消</button>
          <button class="mini-btn" @tap="submit">保存</button>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { adminRequest } from '@/utils/adminRequest.js'

const METHODS = ['GET', 'POST', 'PUT', 'DELETE']

const list = ref([])
const msg = ref('')
const search = ref('')
const cat = ref('')
const expandedId = ref(0)
const testResult = ref({})
const showForm = ref(false)
const form = ref({})

const categories = computed(() => {
  const s = new Set()
  list.value.forEach((d) => d.category && s.add(d.category))
  return Array.from(s)
})

const filtered = computed(() => {
  let arr = list.value
  if (cat.value) arr = arr.filter((d) => d.category === cat.value)
  const kw = search.value.trim().toLowerCase()
  if (kw) {
    arr = arr.filter(
      (d) =>
        (d.name || '').toLowerCase().includes(kw) ||
        (d.path || '').toLowerCase().includes(kw) ||
        (d.description || '').toLowerCase().includes(kw)
    )
  }
  return arr
})

async function load() {
  msg.value = ''
  try {
    const res = await adminRequest('/api/v1/admin/api-definitions')
    if (res.code === 0) list.value = res.data || []
  } catch (e) {
    msg.value = e.message || '加载失败'
  }
}

function toggleDetail(id) {
  expandedId.value = expandedId.value === id ? 0 : id
}

function jsonLen(s) {
  if (!s) return 0
  try {
    const v = JSON.parse(s)
    return Array.isArray(v) ? v.length : Object.keys(v).length
  } catch {
    return s ? 1 : 0
  }
}
function pretty(s) {
  try {
    return JSON.stringify(JSON.parse(s), null, 2)
  } catch {
    return s
  }
}

function openCreate() {
  form.value = {
    name: '', method: 'GET', path: '', description: '', category: '',
    need_auth: false, request_params: '[]', response_example: '{}',
    response_fields: '[]', error_responses: '[]', business_logic: '',
  }
  showForm.value = true
}
function openEdit(d) {
  form.value = { ...d }
  showForm.value = true
}

async function submit() {
  msg.value = ''
  const f = form.value
  if (!f.name || !f.path) {
    msg.value = '接口名称与路径不能为空'
    return
  }
  const body = {
    name: f.name, method: f.method, path: f.path, description: f.description || '',
    category: f.category || '', need_auth: !!f.need_auth,
    request_params: f.request_params || '[]', response_example: f.response_example || '{}',
    response_fields: f.response_fields || '[]', error_responses: f.error_responses || '[]',
    business_logic: f.business_logic || '',
  }
  try {
    const res = f.id
      ? await adminRequest(`/api/v1/admin/api-definitions/${f.id}`, 'PUT', body)
      : await adminRequest('/api/v1/admin/api-definitions', 'POST', body)
    if (res.code === 0) {
      showForm.value = false
      load()
    } else {
      msg.value = res.msg || '保存失败'
    }
  } catch (e) {
    msg.value = e.message || '保存失败'
  }
}

async function toggle(d) {
  try {
    const res = await adminRequest(`/api/v1/admin/api-definitions/${d.id}/toggle`, 'POST')
    if (res.code === 0) d.enabled = res.data?.enabled ?? !d.enabled
    else msg.value = res.msg || '切换失败'
  } catch (e) {
    msg.value = e.message || '切换失败'
  }
}

async function test(d) {
  try {
    const res = await adminRequest(d.path, d.method)
    testResult.value[d.id] = JSON.stringify(res, null, 2)
    expandedId.value = d.id
  } catch (e) {
    testResult.value[d.id] = '请求失败：' + (e.message || '未知错误')
    expandedId.value = d.id
  }
}

function remove(d) {
  uni.showModal({
    title: '删除接口',
    content: `确认删除「${d.name}（${d.path}）」？`,
    success: async (res) => {
      if (!res.confirm) return
      try {
        const r = await adminRequest(`/api/v1/admin/api-definitions/${d.id}`, 'DELETE')
        if (r.code === 0) load()
        else msg.value = r.msg || '删除失败'
      } catch (e) {
        msg.value = e.message || '删除失败'
      }
    },
  })
}

load()
</script>

<style scoped>
.mod { background: transparent; }
.toolbar { display: flex; align-items: center; gap: 12px; margin-bottom: 12px; flex-wrap: wrap; }
.search { flex: 1; min-width: 220px; height: 36px; line-height: 36px; background: #fff; border-radius: 8px; padding: 0 12px; font-size: 13px; }
.tip { font-size: 12px; color: #94a3b8; flex: 1; min-width: 220px; }
.mini-btn { height: 36px; line-height: 36px; font-size: 13px; padding: 0 16px; background: #0ea5a4; color: #fff; border-radius: 8px; margin: 0; }
.mini-btn.ghost { background: #fff; color: #0ea5a4; border: 1px solid #0ea5a4; }
.cats { display: flex; gap: 8px; flex-wrap: wrap; margin-bottom: 12px; }
.chip { font-size: 13px; color: #475569; background: #f1f5f9; border-radius: 8px; padding: 6px 14px; }
.chip-on { background: #0ea5a4; color: #fff; }
.row { display: flex; align-items: center; background: #fff; padding: 12px 16px; border-radius: 8px; margin-bottom: 8px; font-size: 13px; }
.r-wrap { margin-bottom: 8px; }
.r-wrap .row { margin-bottom: 0; }
.head { background: #e2e8f0; font-weight: 600; }
.c-m { width: 70px; }
.tag { font-size: 11px; font-weight: 700; color: #fff; border-radius: 4px; padding: 2px 6px; text-align: center; }
.tag-get { background: #16a34a; }
.tag-post { background: #0ea5a4; }
.tag-put { background: #f59e0b; }
.tag-delete { background: #ef4444; }
.c-name { flex: 1.2; color: #0f172a; }
.c-path { flex: 1.6; color: #0ea5a4; font-size: 12px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.c-cat { width: 90px; color: #475569; }
.c-auth { width: 48px; text-align: center; color: #475569; }
.c-en { width: 56px; text-align: center; }
.c-op { width: 200px; display: flex; gap: 12px; justify-content: flex-end; }
.link { color: #0ea5a4; cursor: pointer; }
.link.danger { color: #ef4444; }
.ok { color: #16a34a; }
.dim { color: #94a3b8; }
.mono { font-family: Consolas, Monaco, monospace; }
.empty { display: block; text-align: center; color: #94a3b8; margin-top: 24px; font-size: 13px; }
.msg { display: block; text-align: center; color: #ef4444; margin-top: 16px; font-size: 13px; }
.mask { position: fixed; inset: 0; background: rgba(0,0,0,.4); display: flex; align-items: center; justify-content: center; z-index: 100; }
.dialog { width: 640px; max-height: 86vh; overflow: auto; background: #fff; border-radius: 12px; padding: 24px; }
.d-title { display: block; font-size: 16px; font-weight: 600; margin-bottom: 16px; }
.f-label { display: block; font-size: 13px; color: #64748b; margin: 12px 0 6px; }
.f-input { height: 38px; line-height: 38px; background: #f1f5f9; border-radius: 8px; padding: 0 12px; font-size: 13px; }
.f-area-sm { width: 100%; height: 64px; background: #f1f5f9; border-radius: 8px; padding: 10px; font-size: 13px; box-sizing: border-box; }
.f-area-md { width: 100%; height: 130px; background: #f1f5f9; border-radius: 8px; padding: 10px; font-size: 13px; box-sizing: border-box; }
.f-inline { display: flex; gap: 16px; }
.f-col { flex: 1; }
.d-actions { display: flex; justify-content: flex-end; gap: 12px; margin-top: 24px; }
.rdetail { background: #f8fafc; border: 1px solid #e2e8f0; border-top: none; border-radius: 0 0 8px 8px; padding: 12px 16px; }
.rd-row { margin-bottom: 10px; }
.rd-row:last-child { margin-bottom: 0; }
.rd-label { display: block; font-size: 12px; color: #0ea5a4; font-weight: 600; margin-bottom: 4px; }
.rd-text { display: block; font-size: 12px; color: #334155; white-space: pre-wrap; word-break: break-all; background: #fff; border-radius: 6px; padding: 8px 10px; }
</style>

<!-- RolesModule.vue - 角色权限管理 -->
<template>
  <view class="mod">
    <view class="toolbar">
      <button class="mini-btn" @tap="openCreate">新建角色</button>
      <button class="mini-btn ghost" @tap="load">刷新</button>
    </view>

    <view class="row head">
      <text class="c-id">ID</text>
      <text class="c-key">标识</text>
      <text class="c-name">名称</text>
      <text class="c-perm">权限</text>
      <text class="c-op">操作</text>
    </view>

    <view class="row" v-for="r in list" :key="r.id">
      <text class="c-id">{{ r.id }}</text>
      <text class="c-key">{{ r.key }}</text>
      <text class="c-name">{{ r.name }}<text class="builtin" v-if="r.builtin">（内置）</text></text>
      <text class="c-perm">{{ permSummary(r) }}</text>
      <view class="c-op">
        <text class="link" @tap="openEdit(r)">编辑</text>
        <text class="link danger" v-if="!r.builtin" @tap="remove(r)">删除</text>
      </view>
    </view>

    <text class="msg" v-if="msg">{{ msg }}</text>

    <view class="mask" v-if="showForm" @tap="showForm = false">
      <view class="dialog" @tap.stop>
        <text class="d-title">{{ form.id ? '编辑角色' : '新建角色' }}</text>

        <template v-if="!form.id">
          <text class="f-label">角色标识（英文，唯一）</text>
          <input class="f-input" v-model="form.key" placeholder="如 operator" />
        </template>

        <text class="f-label">角色名称</text>
        <input class="f-input" v-model="form.name" placeholder="展示名称" />

        <text class="f-label">权限{{ isSuper ? '（超级管理员默认拥有全部权限，不可修改）' : '' }}</text>
        <view class="perm-group" v-for="g in groupedPerms" :key="g.group">
          <text class="g-name">{{ g.group }}</text>
          <view class="g-items">
            <view
              class="perm-item"
              v-for="p in g.items"
              :key="p.key"
              :class="checked[p.key] ? 'perm-on' : ''"
              @tap="toggle(p.key)"
            >
              <text class="cb">{{ checked[p.key] ? '☑' : '☐' }}</text>
              <text>{{ p.name }}</text>
            </view>
          </view>
        </view>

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

const list = ref([])
const perms = ref([])
const msg = ref('')
const showForm = ref(false)
const form = ref({})
const checked = ref({})

const isSuper = computed(() => form.value.key === 'super')

const groupedPerms = computed(() => {
  const map = {}
  for (const p of perms.value) {
    if (!map[p.group]) map[p.group] = { group: p.group, items: [] }
    map[p.group].items.push(p)
  }
  return Object.values(map)
})

function parsePerms(s) {
  try {
    const arr = typeof s === 'string' ? JSON.parse(s) : s
    return Array.isArray(arr) ? arr : []
  } catch (e) {
    return []
  }
}

function permSummary(r) {
  if (r.key === 'super') return '全部权限'
  const arr = parsePerms(r.permissions)
  return arr.length ? arr.join('、') : '无'
}

async function load() {
  msg.value = ''
  try {
    const [rRes, pRes] = await Promise.all([
      adminRequest('/api/v1/admin/roles'),
      adminRequest('/api/v1/admin/permissions'),
    ])
    if (rRes.code === 0) list.value = rRes.data || []
    if (pRes.code === 0) perms.value = pRes.data || []
  } catch (e) {
    msg.value = e.message || '加载失败'
  }
}

function openCreate() {
  form.value = { key: '', name: '' }
  checked.value = {}
  showForm.value = true
}
function openEdit(r) {
  form.value = { id: r.id, key: r.key, name: r.name }
  const arr = parsePerms(r.permissions)
  const map = {}
  arr.forEach((k) => (map[k] = true))
  checked.value = map
  showForm.value = true
}
function toggle(key) {
  if (isSuper.value) return
  checked.value = { ...checked.value, [key]: !checked.value[key] }
}

async function submit() {
  msg.value = ''
  const permissions = Object.keys(checked.value).filter((k) => checked.value[k])
  try {
    let res
    if (form.value.id) {
      res = await adminRequest(`/api/v1/admin/roles/${form.value.id}`, 'PUT', {
        name: form.value.name,
        permissions,
      })
    } else {
      res = await adminRequest('/api/v1/admin/roles', 'POST', {
        key: form.value.key,
        name: form.value.name,
        permissions,
      })
    }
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

function remove(r) {
  uni.showModal({
    title: '删除角色',
    content: `确认删除「${r.name}」？`,
    success: async (res) => {
      if (!res.confirm) return
      try {
        const r2 = await adminRequest(`/api/v1/admin/roles/${r.id}`, 'DELETE')
        if (r2.code === 0) load()
        else msg.value = r2.msg || '删除失败'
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
.toolbar { display: flex; gap: 12px; margin-bottom: 16px; }
.mini-btn { height: 36px; line-height: 36px; font-size: 13px; padding: 0 16px; background: #0ea5a4; color: #fff; border-radius: 8px; margin: 0; }
.mini-btn.ghost { background: #fff; color: #0ea5a4; border: 1px solid #0ea5a4; }
.row { display: flex; align-items: center; background: #fff; padding: 12px 16px; border-radius: 8px; margin-bottom: 8px; font-size: 13px; }
.head { background: #e2e8f0; font-weight: 600; }
.c-id { width: 60px; }
.c-key { width: 140px; color: #64748b; }
.c-name { width: 180px; }
.builtin { color: #94a3b8; }
.c-perm { flex: 1; color: #475569; word-break: break-all; }
.c-op { width: 140px; display: flex; gap: 12px; justify-content: flex-end; }
.link { color: #0ea5a4; cursor: pointer; }
.link.danger { color: #ef4444; }
.msg { display: block; text-align: center; color: #ef4444; margin-top: 16px; font-size: 13px; }
.mask { position: fixed; inset: 0; background: rgba(0,0,0,.4); display: flex; align-items: center; justify-content: center; z-index: 100; }
.dialog { width: 480px; max-height: 80vh; overflow: auto; background: #fff; border-radius: 12px; padding: 24px; }
.d-title { display: block; font-size: 16px; font-weight: 600; margin-bottom: 16px; }
.f-label { display: block; font-size: 13px; color: #64748b; margin: 12px 0 6px; }
.f-input { height: 38px; line-height: 38px; background: #f1f5f9; border-radius: 8px; padding: 0 12px; font-size: 13px; }
.perm-group { margin-bottom: 10px; }
.g-name { display: block; font-size: 12px; color: #94a3b8; margin-bottom: 6px; }
.g-items { display: flex; flex-wrap: wrap; gap: 10px; }
.perm-item { display: flex; align-items: center; gap: 4px; font-size: 13px; color: #334155; background: #f1f5f9; border-radius: 6px; padding: 6px 10px; cursor: pointer; }
.perm-on { background: #ccfbf1; color: #0f766e; }
.cb { font-size: 13px; }
.d-actions { display: flex; justify-content: flex-end; gap: 12px; margin-top: 24px; }
</style>

<!-- AdminsModule.vue - 管理员账号管理 -->
<template>
  <view class="mod">
    <view class="toolbar">
      <button class="mini-btn" @tap="openCreate">新建管理员</button>
      <button class="mini-btn ghost" @tap="load">刷新</button>
    </view>

    <view class="row head">
      <text class="c-id">ID</text>
      <text class="c-user">账号</text>
      <text class="c-nick">昵称</text>
      <text class="c-role">角色</text>
      <text class="c-status">状态</text>
      <text class="c-op">操作</text>
    </view>

    <view class="row" v-for="a in list" :key="a.id">
      <text class="c-id">{{ a.id }}</text>
      <text class="c-user">{{ a.username }}</text>
      <text class="c-nick">{{ a.nickname || '-' }}</text>
      <text class="c-role">{{ roleName(a.role_key) }}</text>
      <text class="c-status" :class="a.status === 1 ? 'on' : 'off'">{{ a.status === 1 ? '启用' : '停用' }}</text>
      <view class="c-op">
        <text class="link" @tap="openEdit(a)">编辑</text>
        <text class="link" @tap="resetPwd(a)">重置密码</text>
        <text class="link danger" v-if="a.id !== myId" @tap="remove(a)">删除</text>
      </view>
    </view>

    <text class="msg" v-if="msg">{{ msg }}</text>

    <view class="mask" v-if="showForm" @tap="showForm = false">
      <view class="dialog" @tap.stop>
        <text class="d-title">{{ form.id ? '编辑管理员' : '新建管理员' }}</text>

        <template v-if="!form.id">
          <text class="f-label">账号</text>
          <input class="f-input" v-model="form.username" placeholder="登录账号" />
        </template>

        <text class="f-label">昵称</text>
        <input class="f-input" v-model="form.nickname" placeholder="显示昵称" />

        <text class="f-label">角色</text>
        <picker :range="roleOptions" range-key="name" @change="onRoleChange">
          <view class="f-input picker">{{ currentRoleName || '请选择角色' }}</view>
        </picker>

        <template v-if="!form.id">
          <text class="f-label">初始密码（至少 8 位）</text>
          <input class="f-input" v-model="form.password" type="password" placeholder="至少 8 位" />
        </template>

        <template v-else>
          <text class="f-label">状态</text>
          <picker :range="statusOptions" range-key="label" @change="onStatusChange">
            <view class="f-input picker">{{ form.status === 1 ? '启用' : '停用' }}</view>
          </picker>
        </template>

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
import { adminRequest, getAdminInfo } from '@/utils/adminRequest.js'

const list = ref([])
const roles = ref([])
const msg = ref('')
const showForm = ref(false)
const form = ref({})
const myId = getAdminInfo()?.id

const roleOptions = computed(() => roles.value.map((r) => ({ key: r.key, name: r.name })))
const statusOptions = [
  { value: 1, label: '启用' },
  { value: 0, label: '停用' },
]
const currentRoleName = computed(() => {
  const r = roles.value.find((x) => x.key === form.value.role_key)
  return r ? r.name : ''
})

function roleName(key) {
  const r = roles.value.find((x) => x.key === key)
  return r ? r.name : key
}

async function load() {
  msg.value = ''
  try {
    const [aRes, rRes] = await Promise.all([
      adminRequest('/api/v1/admin/admins'),
      adminRequest('/api/v1/admin/roles'),
    ])
    if (aRes.code === 0) list.value = aRes.data || []
    if (rRes.code === 0) roles.value = rRes.data || []
  } catch (e) {
    msg.value = e.message || '加载失败'
  }
}

function openCreate() {
  form.value = { username: '', nickname: '', role_key: 'viewer', password: '' }
  showForm.value = true
}
function openEdit(a) {
  form.value = { id: a.id, nickname: a.nickname, role_key: a.role_key, status: a.status }
  showForm.value = true
}
function onRoleChange(e) {
  form.value.role_key = roleOptions.value[e.detail.value]?.key
}
function onStatusChange(e) {
  form.value.status = statusOptions[e.detail.value]?.value
}

async function submit() {
  msg.value = ''
  try {
    let res
    if (form.value.id) {
      res = await adminRequest(`/api/v1/admin/admins/${form.value.id}`, 'PUT', {
        nickname: form.value.nickname,
        role_key: form.value.role_key,
        status: form.value.status,
      })
    } else {
      res = await adminRequest('/api/v1/admin/admins', 'POST', form.value)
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

async function resetPwd(a) {
  const pwd = uni.showModal ? await promptPwd() : null
  if (!pwd) return
  try {
    const res = await adminRequest(`/api/v1/admin/admins/${a.id}/password`, 'PUT', { password: pwd })
    if (res.code !== 0) msg.value = res.msg || '重置失败'
    else msg.value = ''
  } catch (e) {
    msg.value = e.message || '重置失败'
  }
}

function promptPwd() {
  return new Promise((resolve) => {
    uni.showModal({
      title: '重置密码',
      editable: true,
      placeholderText: '输入新密码（至少 8 位）',
      success: (r) => resolve(r.confirm ? r.content : null),
      fail: () => resolve(null),
    })
  })
}

function remove(a) {
  uni.showModal({
    title: '删除管理员',
    content: `确认删除「${a.username}」？`,
    success: async (r) => {
      if (!r.confirm) return
      try {
        const res = await adminRequest(`/api/v1/admin/admins/${a.id}`, 'DELETE')
        if (res.code === 0) load()
        else msg.value = res.msg || '删除失败'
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
.c-user { flex: 1; }
.c-nick { flex: 1; }
.c-role { flex: 1; }
.c-status { width: 70px; }
.on { color: #16a34a; }
.off { color: #ef4444; }
.c-op { width: 220px; display: flex; gap: 12px; justify-content: flex-end; }
.link { color: #0ea5a4; cursor: pointer; }
.link.danger { color: #ef4444; }
.msg { display: block; text-align: center; color: #ef4444; margin-top: 16px; font-size: 13px; }
.mask { position: fixed; inset: 0; background: rgba(0,0,0,.4); display: flex; align-items: center; justify-content: center; z-index: 100; }
.dialog { width: 420px; background: #fff; border-radius: 12px; padding: 24px; }
.d-title { display: block; font-size: 16px; font-weight: 600; margin-bottom: 16px; }
.f-label { display: block; font-size: 13px; color: #64748b; margin: 12px 0 6px; }
.f-input { height: 38px; line-height: 38px; background: #f1f5f9; border-radius: 8px; padding: 0 12px; font-size: 13px; }
.f-input.picker { color: #334155; }
.d-actions { display: flex; justify-content: flex-end; gap: 12px; margin-top: 24px; }
</style>

<!-- PersonalityModule.vue - AI 性格标签管理 -->
<template>
  <view class="mod">
    <view class="toolbar">
      <button class="mini-btn" @tap="openCreate">新建标签</button>
      <button class="mini-btn ghost" @tap="load">刷新</button>
      <text class="tip">标签保存后立即生效于图鉴与 AI 解读。</text>
    </view>

    <view class="row head">
      <text class="c-id">ID</text>
      <text class="c-key">标识</text>
      <text class="c-name">名称</text>
      <text class="c-desc">描述</text>
      <text class="c-sort">排序</text>
      <text class="c-op">操作</text>
    </view>

    <view class="row" v-for="l in list" :key="l.id">
      <text class="c-id">{{ l.id }}</text>
      <text class="c-key">{{ l.label_key }}</text>
      <text class="c-name">{{ l.name }}</text>
      <text class="c-desc">{{ l.description }}</text>
      <text class="c-sort">{{ l.sort }}</text>
      <view class="c-op">
        <text class="link" @tap="openEdit(l)">编辑</text>
        <text class="link danger" @tap="remove(l)">删除</text>
      </view>
    </view>

    <text class="msg" v-if="msg">{{ msg }}</text>

    <view class="mask" v-if="showForm" @tap="showForm = false">
      <view class="dialog" @tap.stop>
        <text class="d-title">{{ form.id ? '编辑标签' : '新建标签' }}</text>

        <text class="f-label">标识（唯一，建议英文/拼音）</text>
        <input class="f-input" v-model="form.label_key" placeholder="如 咸涩佬" />

        <text class="f-label">名称</text>
        <input class="f-input" v-model="form.name" placeholder="展示名称" />

        <text class="f-label">性格描述</text>
        <textarea class="f-area-sm" v-model="form.description" placeholder="性格描述" />

        <text class="f-label">典型潮汕场景</text>
        <textarea class="f-area-sm" v-model="form.scene" placeholder="典型场景" />

        <text class="f-label">核心特质</text>
        <textarea class="f-area-sm" v-model="form.traits" placeholder="核心特质" />

        <text class="f-label">生活建议</text>
        <textarea class="f-area-sm" v-model="form.advice" placeholder="生活建议" />

        <text class="f-label">排序（越小越靠前）</text>
        <input class="f-input" v-model.number="form.sort" type="number" placeholder="0" />

        <view class="d-actions">
          <button class="mini-btn ghost" @tap="showForm = false">取消</button>
          <button class="mini-btn" @tap="submit">保存</button>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { adminRequest } from '@/utils/adminRequest.js'

const list = ref([])
const msg = ref('')
const showForm = ref(false)
const form = ref({})

async function load() {
  msg.value = ''
  try {
    const res = await adminRequest('/api/v1/admin/personality-labels')
    if (res.code === 0) list.value = res.data || []
  } catch (e) {
    msg.value = e.message || '加载失败'
  }
}

function openCreate() {
  form.value = { label_key: '', name: '', description: '', scene: '', traits: '', advice: '', sort: 0 }
  showForm.value = true
}
function openEdit(l) {
  form.value = { ...l }
  showForm.value = true
}

async function submit() {
  msg.value = ''
  const body = {
    label_key: form.value.label_key,
    name: form.value.name,
    description: form.value.description,
    scene: form.value.scene,
    traits: form.value.traits,
    advice: form.value.advice,
    sort: Number(form.value.sort) || 0,
  }
  try {
    let res
    if (form.value.id) {
      res = await adminRequest(`/api/v1/admin/personality-labels/${form.value.id}`, 'PUT', body)
    } else {
      res = await adminRequest('/api/v1/admin/personality-labels', 'POST', body)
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

function remove(l) {
  uni.showModal({
    title: '删除标签',
    content: `确认删除「${l.name}」？`,
    success: async (res) => {
      if (!res.confirm) return
      try {
        const r = await adminRequest(`/api/v1/admin/personality-labels/${l.id}`, 'DELETE')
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
.toolbar { display: flex; align-items: center; gap: 12px; margin-bottom: 16px; }
.tip { font-size: 12px; color: #94a3b8; }
.mini-btn { height: 36px; line-height: 36px; font-size: 13px; padding: 0 16px; background: #0ea5a4; color: #fff; border-radius: 8px; margin: 0; }
.mini-btn.ghost { background: #fff; color: #0ea5a4; border: 1px solid #0ea5a4; }
.row { display: flex; align-items: center; background: #fff; padding: 12px 16px; border-radius: 8px; margin-bottom: 8px; font-size: 13px; }
.head { background: #e2e8f0; font-weight: 600; }
.c-id { width: 50px; }
.c-key { width: 120px; color: #64748b; }
.c-name { width: 120px; }
.c-desc { flex: 1; color: #475569; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.c-sort { width: 60px; text-align: center; }
.c-op { width: 120px; display: flex; gap: 12px; justify-content: flex-end; }
.link { color: #0ea5a4; cursor: pointer; }
.link.danger { color: #ef4444; }
.msg { display: block; text-align: center; color: #ef4444; margin-top: 16px; font-size: 13px; }
.mask { position: fixed; inset: 0; background: rgba(0,0,0,.4); display: flex; align-items: center; justify-content: center; z-index: 100; }
.dialog { width: 560px; max-height: 80vh; overflow: auto; background: #fff; border-radius: 12px; padding: 24px; }
.d-title { display: block; font-size: 16px; font-weight: 600; margin-bottom: 16px; }
.f-label { display: block; font-size: 13px; color: #64748b; margin: 12px 0 6px; }
.f-input { height: 38px; line-height: 38px; background: #f1f5f9; border-radius: 8px; padding: 0 12px; font-size: 13px; }
.f-area-sm { width: 100%; height: 70px; background: #f1f5f9; border-radius: 8px; padding: 10px; font-size: 13px; box-sizing: border-box; }
.d-actions { display: flex; justify-content: flex-end; gap: 12px; margin-top: 24px; }
</style>

<!-- TopicsModule.vue - 话题 / 人设文案管理 -->
<template>
  <view class="mod">
    <view class="toolbar">
      <button class="mini-btn" @tap="openCreate">新建话题</button>
      <button class="mini-btn ghost" @tap="load">刷新</button>
      <text class="tip">话题保存后立即生效于「活头仔」话题列表与 AI 对话。</text>
    </view>

    <view class="row head">
      <text class="c-id">ID</text>
      <text class="c-key">标识</text>
      <text class="c-name">名称</text>
      <text class="c-desc">介绍</text>
      <text class="c-sort">排序</text>
      <text class="c-op">操作</text>
    </view>

    <view class="row" v-for="t in list" :key="t.id">
      <text class="c-id">{{ t.id }}</text>
      <text class="c-key">{{ t.topic_key }}</text>
      <text class="c-name">{{ t.name }}</text>
      <text class="c-desc">{{ t.description }}</text>
      <text class="c-sort">{{ t.sort }}</text>
      <view class="c-op">
        <text class="link" @tap="openEdit(t)">编辑</text>
        <text class="link danger" @tap="remove(t)">删除</text>
      </view>
    </view>

    <text class="msg" v-if="msg">{{ msg }}</text>

    <view class="mask" v-if="showForm" @tap="showForm = false">
      <view class="dialog" @tap.stop>
        <text class="d-title">{{ form.id ? '编辑话题' : '新建话题' }}</text>

        <text class="f-label">标识（唯一，如 chat/history）</text>
        <input class="f-input" v-model="form.topic_key" placeholder="如 chat" />

        <text class="f-label">名称</text>
        <input class="f-input" v-model="form.name" placeholder="展示名称" />

        <text class="f-label">一句话介绍</text>
        <input class="f-input" v-model="form.description" placeholder="话题介绍" />

        <text class="f-label">角色 / 任务设定（注入 Prompt）</text>
        <textarea class="f-area-sm" v-model="form.intro" placeholder="注入 AI 的角色设定" />

        <text class="f-label">输入框占位文案</text>
        <input class="f-input" v-model="form.placeholder" placeholder="如 跟活头仔唠唠..." />

        <text class="f-label">首次进入招呼语</text>
        <textarea class="f-area-sm" v-model="form.greeting" placeholder="首次进入时的问候" />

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
    const res = await adminRequest('/api/v1/admin/topics')
    if (res.code === 0) list.value = res.data || []
  } catch (e) {
    msg.value = e.message || '加载失败'
  }
}

function openCreate() {
  form.value = { topic_key: '', name: '', description: '', intro: '', placeholder: '', greeting: '', sort: 0 }
  showForm.value = true
}
function openEdit(t) {
  form.value = { ...t }
  showForm.value = true
}

async function submit() {
  msg.value = ''
  const body = {
    topic_key: form.value.topic_key,
    name: form.value.name,
    description: form.value.description,
    intro: form.value.intro,
    placeholder: form.value.placeholder,
    greeting: form.value.greeting,
    sort: Number(form.value.sort) || 0,
  }
  try {
    let res
    if (form.value.id) {
      res = await adminRequest(`/api/v1/admin/topics/${form.value.id}`, 'PUT', body)
    } else {
      res = await adminRequest('/api/v1/admin/topics', 'POST', body)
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

function remove(t) {
  uni.showModal({
    title: '删除话题',
    content: `确认删除「${t.name}」？`,
    success: async (res) => {
      if (!res.confirm) return
      try {
        const r = await adminRequest(`/api/v1/admin/topics/${t.id}`, 'DELETE')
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

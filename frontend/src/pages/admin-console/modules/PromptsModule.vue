<!-- PromptsModule.vue - AI 提示词片段管理 -->
<template>
  <view class="mod">
    <view class="toolbar">
      <button class="mini-btn ghost" @tap="load">刷新</button>
      <text class="tip">提示词保存后立即生效于 AI 对话，无需重启服务。</text>
    </view>

    <view class="row head">
      <text class="c-name">名称</text>
      <text class="c-key">标识</text>
      <text class="c-desc">用途</text>
      <text class="c-op">操作</text>
    </view>

    <view class="row" v-for="b in list" :key="b.id">
      <text class="c-name">{{ b.name }}</text>
      <text class="c-key">{{ b.block_key }}</text>
      <text class="c-desc">{{ b.description }}</text>
      <view class="c-op">
        <text class="link" @tap="openEdit(b)">编辑</text>
      </view>
    </view>

    <text class="msg" v-if="msg">{{ msg }}</text>

    <view class="mask" v-if="showForm" @tap="showForm = false">
      <view class="dialog" @tap.stop>
        <text class="d-title">编辑提示词 · {{ form.name }}</text>
        <text class="f-label">标识（只读）</text>
        <input class="f-input" :value="form.block_key" disabled />
        <text class="f-label">提示词正文</text>
        <textarea class="f-area" v-model="form.content" />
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
    const res = await adminRequest('/api/v1/admin/prompts')
    if (res.code === 0) list.value = res.data || []
  } catch (e) {
    msg.value = e.message || '加载失败'
  }
}

function openEdit(b) {
  form.value = { id: b.id, name: b.name, block_key: b.block_key, content: b.content }
  showForm.value = true
}

async function submit() {
  msg.value = ''
  try {
    const res = await adminRequest(`/api/v1/admin/prompts/${form.value.id}`, 'PUT', {
      name: form.value.name,
      content: form.value.content,
    })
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
.c-name { width: 180px; }
.c-key { width: 200px; color: #64748b; }
.c-desc { flex: 1; color: #475569; word-break: break-all; }
.c-op { width: 100px; display: flex; gap: 12px; justify-content: flex-end; }
.link { color: #0ea5a4; cursor: pointer; }
.msg { display: block; text-align: center; color: #ef4444; margin-top: 16px; font-size: 13px; }
.mask { position: fixed; inset: 0; background: rgba(0,0,0,.4); display: flex; align-items: center; justify-content: center; z-index: 100; }
.dialog { width: 640px; max-height: 80vh; overflow: auto; background: #fff; border-radius: 12px; padding: 24px; }
.d-title { display: block; font-size: 16px; font-weight: 600; margin-bottom: 16px; }
.f-label { display: block; font-size: 13px; color: #64748b; margin: 12px 0 6px; }
.f-input { height: 38px; line-height: 38px; background: #f1f5f9; border-radius: 8px; padding: 0 12px; font-size: 13px; }
.f-area { width: 100%; height: 240px; background: #f1f5f9; border-radius: 8px; padding: 12px; font-size: 13px; box-sizing: border-box; }
.d-actions { display: flex; justify-content: flex-end; gap: 12px; margin-top: 24px; }
</style>

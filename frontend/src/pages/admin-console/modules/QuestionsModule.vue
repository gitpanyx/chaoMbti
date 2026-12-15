<!-- QuestionsModule.vue - 测评题库管理 -->
<template>
  <view class="mod">
    <view class="toolbar">
      <button class="mini-btn" @tap="openCreate">新建题目</button>
      <button class="mini-btn ghost" @tap="load">刷新</button>
      <text class="tip">题号（从 0 起）与前端答案索引对应，建议保持连续；保存后立即生效于 AI 解读。</text>
    </view>

    <view class="row head">
      <text class="c-seq">题号</text>
      <text class="c-q">题干</text>
      <text class="c-a">A 选项</text>
      <text class="c-b">B 选项</text>
      <text class="c-c">C 选项</text>
      <text class="c-op">操作</text>
    </view>

    <view class="row" v-for="q in list" :key="q.id">
      <text class="c-seq">{{ q.seq }}</text>
      <text class="c-q">{{ q.question }}</text>
      <text class="c-a">{{ q.option_a }}</text>
      <text class="c-b">{{ q.option_b }}</text>
      <text class="c-c">{{ q.option_c }}</text>
      <view class="c-op">
        <text class="link" @tap="openEdit(q)">编辑</text>
        <text class="link danger" @tap="remove(q)">删除</text>
      </view>
    </view>

    <text class="msg" v-if="msg">{{ msg }}</text>

    <view class="mask" v-if="showForm" @tap="showForm = false">
      <view class="dialog" @tap.stop>
        <text class="d-title">{{ form.id ? '编辑题目' : '新建题目' }}</text>

        <text class="f-label">题号（从 0 起）</text>
        <input class="f-input" v-model.number="form.seq" type="number" placeholder="0" />

        <text class="f-label">题干</text>
        <textarea class="f-area-sm" v-model="form.question" placeholder="题目内容" />

        <text class="f-label">A 选项</text>
        <textarea class="f-area-sm" v-model="form.option_a" placeholder="A 选项内容" />

        <text class="f-label">B 选项</text>
        <textarea class="f-area-sm" v-model="form.option_b" placeholder="B 选项内容" />

        <text class="f-label">C 选项（可选，留空则该题只有 A/B）</text>
        <textarea class="f-area-sm" v-model="form.option_c" placeholder="C 选项内容" />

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
    const res = await adminRequest('/api/v1/admin/questions')
    if (res.code === 0) list.value = res.data || []
  } catch (e) {
    msg.value = e.message || '加载失败'
  }
}

function openCreate() {
  const nextSeq = list.value.length ? Math.max(...list.value.map((q) => q.seq)) + 1 : 0
  form.value = { seq: nextSeq, question: '', option_a: '', option_b: '', option_c: '' }
  showForm.value = true
}
function openEdit(q) {
  form.value = { ...q }
  showForm.value = true
}

async function submit() {
  msg.value = ''
  const body = {
    seq: Number(form.value.seq) || 0,
    question: form.value.question,
    option_a: form.value.option_a,
    option_b: form.value.option_b,
    option_c: form.value.option_c || '',
  }
  try {
    let res
    if (form.value.id) {
      res = await adminRequest(`/api/v1/admin/questions/${form.value.id}`, 'PUT', body)
    } else {
      res = await adminRequest('/api/v1/admin/questions', 'POST', body)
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

function remove(q) {
  uni.showModal({
    title: '删除题目',
    content: `确认删除第 ${q.seq} 题？`,
    success: async (res) => {
      if (!res.confirm) return
      try {
        const r = await adminRequest(`/api/v1/admin/questions/${q.id}`, 'DELETE')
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
.c-seq { width: 60px; text-align: center; }
.c-q { flex: 1.4; color: #0f172a; }
.c-a { flex: 1; color: #475569; }
.c-b { flex: 1; color: #475569; }
.c-c { flex: 1; color: #475569; }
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

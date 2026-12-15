<!-- UsersModule.vue - 用户管理（PC 表格） -->
<template>
  <view class="mod">
    <view class="toolbar">
      <input class="search" v-model="keyword" placeholder="搜索昵称 / 手机号" @confirm="reload" />
      <button class="mini-btn" @tap="reload">搜索</button>
    </view>

    <view class="row head">
      <text class="c-id">ID</text>
      <text class="c-name">昵称</text>
      <text class="c-phone">手机号</text>
      <text class="c-op">操作</text>
    </view>

    <view class="row" v-for="u in list" :key="u.id">
      <text class="c-id">{{ u.id }}</text>
      <text class="c-name">{{ u.nickname || '游客' }}</text>
      <text class="c-phone">{{ u.phone || '-' }}</text>
      <text class="c-op link" @tap="openDetail(u.id)">详情</text>
    </view>

    <view class="pager">
      <button class="mini-btn ghost" :disabled="page <= 1" @tap="prev">上一页</button>
      <text class="pager-text">{{ page }} / {{ maxPage }}（共 {{ total }} 条）</text>
      <button class="mini-btn ghost" :disabled="page >= maxPage" @tap="next">下一页</button>
    </view>

    <view class="mask" v-if="detail" @tap="detail = null">
      <view class="dialog" @tap.stop>
        <text class="d-title">用户详情 #{{ detail.user.id }}</text>
        <text class="d-line">昵称：{{ detail.user.nickname || '游客' }}</text>
        <text class="d-line">手机号：{{ detail.user.phone || '-' }}</text>
        <text class="d-line">测评记录：{{ detail.assessment_count }} 次</text>
        <text class="d-line">合盘记录：{{ detail.relation_count }} 次</text>
        <button class="mini-btn" @tap="detail = null">关闭</button>
      </view>
    </view>

    <text class="msg" v-if="msg">{{ msg }}</text>
  </view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { adminRequest } from '@/utils/adminRequest.js'

const list = ref([])
const total = ref(0)
const page = ref(1)
const size = 20
const keyword = ref('')
const detail = ref(null)
const msg = ref('')

const maxPage = computed(() => Math.max(1, Math.ceil(total.value / size)))

async function load() {
  msg.value = ''
  try {
    const res = await adminRequest(
      `/api/v1/admin/users?page=${page.value}&size=${size}&keyword=${encodeURIComponent(keyword.value)}`
    )
    if (res.code === 0) {
      list.value = res.data.list || []
      total.value = res.data.total || 0
    } else {
      msg.value = res.msg || '加载失败'
    }
  } catch (e) {
    msg.value = e.message || '加载失败'
  }
}

function reload() {
  page.value = 1
  load()
}
function prev() {
  if (page.value > 1) { page.value--; load() }
}
function next() {
  if (page.value < maxPage.value) { page.value++; load() }
}
async function openDetail(id) {
  try {
    const res = await adminRequest(`/api/v1/admin/users/${id}`)
    if (res.code === 0) detail.value = res.data
  } catch (e) {
    msg.value = e.message || '加载失败'
  }
}

load()
</script>

<style scoped>
.mod { background: transparent; }
.toolbar { display: flex; gap: 12px; margin-bottom: 16px; }
.search { flex: 1; max-width: 320px; height: 36px; background: #fff; border: 1px solid #e2e8f0; border-radius: 8px; padding: 0 12px; font-size: 13px; }
.mini-btn { height: 36px; line-height: 36px; font-size: 13px; padding: 0 16px; background: #0ea5a4; color: #fff; border-radius: 8px; margin: 0; }
.mini-btn.ghost { background: #fff; color: #0ea5a4; border: 1px solid #0ea5a4; }
.row { display: flex; align-items: center; background: #fff; padding: 12px 16px; border-radius: 8px; margin-bottom: 8px; font-size: 13px; }
.head { background: #e2e8f0; font-weight: 600; }
.c-id { width: 80px; }
.c-name { flex: 1; }
.c-phone { flex: 1; color: #64748b; }
.c-op { width: 80px; text-align: center; }
.link { color: #0ea5a4; cursor: pointer; }
.pager { display: flex; align-items: center; justify-content: space-between; margin-top: 16px; }
.pager-text { font-size: 13px; color: #64748b; }
.mask { position: fixed; inset: 0; background: rgba(0,0,0,.4); display: flex; align-items: center; justify-content: center; z-index: 100; }
.dialog { width: 420px; background: #fff; border-radius: 12px; padding: 24px; }
.d-title { display: block; font-size: 16px; font-weight: 600; margin-bottom: 16px; }
.d-line { display: block; font-size: 14px; color: #334155; margin-bottom: 10px; }
.msg { display: block; text-align: center; color: #ef4444; margin-top: 16px; font-size: 13px; }
</style>

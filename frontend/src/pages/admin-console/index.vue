<!-- index.vue - PC 管理后台布局 shell（仅 PC 可进入，与 C 端隔离） -->
<template>
  <view class="pc-root">
    <!-- 非 PC / 非 H5 拦截 -->
    <view class="block" v-if="blocked">
      <text class="block-title">请在电脑浏览器访问管理后台</text>
      <text class="block-desc">管理后台仅支持 PC 端使用</text>
    </view>

    <template v-else>
      <view class="sidebar">
        <text class="brand">潮汕人格 · 管理后台</text>
        <view
          v-for="m in menu"
          :key="m.key"
          :class="['nav', current === m.key ? 'nav-active' : '']"
          @tap="current = m.key"
        >
          <text class="nav-label">{{ m.label }}</text>
          <text class="soon-badge" v-if="m.soon">开发中</text>
        </view>
      </view>

      <view class="main">
        <view class="topbar">
          <text class="crumb">{{ currentLabel }}</text>
          <view class="user">
            <text class="u-name">{{ info.nickname || info.username }}</text>
            <button class="logout" @tap="logout">退出登录</button>
          </view>
        </view>
        <view class="content">
          <component :is="currentComp" />
        </view>
      </view>
    </template>
  </view>
</template>

<script setup>
import { ref, computed, shallowRef } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { adminRequest, getAdminToken, setAdminInfo, getAdminInfo, clearAdminToken, clearAdminInfo } from '@/utils/adminRequest.js'
import { isPC, visibleMenu } from '@/utils/adminGuard.js'
import Dashboard from './modules/DashboardModule.vue'
import Users from './modules/UsersModule.vue'
import Usage from './modules/UsageModule.vue'
import Eval from './modules/EvalModule.vue'
import Admins from './modules/AdminsModule.vue'
import Roles from './modules/RolesModule.vue'
import Prompts from './modules/PromptsModule.vue'
import Personality from './modules/PersonalityModule.vue'
import Questions from './modules/QuestionsModule.vue'
import Topics from './modules/TopicsModule.vue'
import Quota from './modules/QuotaModule.vue'
import Records from './modules/RecordsModule.vue'
import Apis from './modules/ApisModule.vue'
import ComingSoon from './modules/ComingSoonModule.vue'

const blocked = ref(false)
const menu = ref([])
const current = ref('')
const info = ref(getAdminInfo() || {})
const comps = { dashboard: shallowRef(Dashboard), users: shallowRef(Users), usage: shallowRef(Usage), eval: shallowRef(Eval), admins: shallowRef(Admins), roles: shallowRef(Roles), prompts: shallowRef(Prompts), personality: shallowRef(Personality), questions: shallowRef(Questions), topics: shallowRef(Topics), quota: shallowRef(Quota), records: shallowRef(Records), apis: shallowRef(Apis) }

const currentComp = computed(() => comps[current.value]?.value || ComingSoon)
const currentLabel = computed(() => menu.value.find((m) => m.key === current.value)?.label || '')

onLoad(async () => {
  if (!isPC()) {
    blocked.value = true
    return
  }
  if (!getAdminToken()) {
    uni.redirectTo({ url: '/pages/admin-login/admin-login' })
    return
  }
  try {
    const res = await adminRequest('/api/v1/admin/me')
    if (res.code === 0) {
      info.value = res.data
      setAdminInfo(res.data)
    }
  } catch (e) {
    return
  }
  menu.value = visibleMenu()
  if (!menu.value.length) {
    uni.showToast({ title: '无可用权限', icon: 'none' })
    return
  }
  current.value = menu.value[0].key
})

function logout() {
  clearAdminToken()
  clearAdminInfo()
  uni.redirectTo({ url: '/pages/admin-login/admin-login' })
}
</script>

<style scoped>
.pc-root { display: flex; height: 100vh; background: #f1f5f9; }
.sidebar { width: 220px; background: #0f172a; padding: 24px 0; display: flex; flex-direction: column; }
.brand { color: #e2e8f0; font-size: 16px; font-weight: 600; padding: 0 20px 24px; }
.nav { display: flex; align-items: center; justify-content: space-between; color: #cbd5e1; font-size: 14px; padding: 12px 20px; cursor: pointer; }
.nav:hover { background: #1e293b; }
.nav-active { background: #0ea5a4; color: #fff; }
.nav-label { flex: 1; }
.soon-badge { font-size: 10px; color: #fbbf24; border: 1px solid #fbbf24; border-radius: 4px; padding: 1px 4px; }
.nav-active .soon-badge { color: #fff; border-color: #fff; }
.main { flex: 1; display: flex; flex-direction: column; min-width: 0; }
.topbar { height: 56px; background: #fff; display: flex; align-items: center; justify-content: space-between; padding: 0 24px; box-shadow: 0 1px 2px rgba(0,0,0,.05); }
.crumb { font-size: 15px; font-weight: 600; color: #0f172a; }
.user { display: flex; align-items: center; gap: 16px; }
.u-name { font-size: 13px; color: #334155; }
.logout { font-size: 12px; color: #0ea5a4; background: #fff; border: 1px solid #0ea5a4; border-radius: 6px; padding: 4px 12px; margin: 0; }
.content { flex: 1; overflow: auto; padding: 24px; }
.block { flex: 1; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 12px; }
.block-title { font-size: 20px; font-weight: 600; color: #0f172a; }
.block-desc { font-size: 14px; color: #64748b; }
</style>

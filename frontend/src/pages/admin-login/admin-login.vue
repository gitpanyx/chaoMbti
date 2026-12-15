<!--
  admin-login.vue - 管理后台登录
  PC 端登录后进入完整管理后台；移动端登录用于解锁「开发者模式」入口。
-->
<template>
  <view class="login">
    <view class="card">
      <text class="title">管理后台</text>
      <input class="input" v-model="username" placeholder="管理员账号" />
      <input class="input" v-model="password" type="password" placeholder="密码" />
      <button class="btn" :disabled="loading" @tap="submit">登 录</button>
      <text class="hint" v-if="!isPCEnv">移动端登录后仅解锁「开发者模式」，完整后台请在电脑浏览器访问</text>
      <text class="err" v-if="msg">{{ msg }}</text>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { request } from '@/utils/request.js'
import { setAdminToken, setAdminInfo, adminRequestQuiet } from '@/utils/adminRequest.js'
import { isPC } from '@/utils/adminGuard.js'

const username = ref('')
const password = ref('')
const loading = ref(false)
const msg = ref('')
const isPCEnv = isPC()

async function submit() {
  if (!username.value || !password.value) {
    msg.value = '请输入账号和密码'
    return
  }
  loading.value = true
  msg.value = ''
  try {
    const res = await request('/api/v1/admin/login', 'POST', {
      username: username.value,
      password: password.value,
    })
    const body = res.data || {}
    if (body.code === 0 && body.data?.token) {
      setAdminToken(body.data.token)
      // 静默拉取管理员信息（含权限），失败也不跳登录页、不阻断登录
      try {
        const me = await adminRequestQuiet('/api/v1/admin/me')
        if (me.statusCode === 200 && me.body && me.body.code === 0) setAdminInfo(me.body.data)
      } catch (e) {
        // 拉取失败不阻断登录，进入后台后会再次拉取
      }
      if (isPCEnv) {
        uni.redirectTo({ url: '/pages/admin-console/index' })
      } else {
        // 移动端：返回上一页（首页/我的），入口将在 onShow 时刷新
        uni.showToast({ title: '登录成功', icon: 'success' })
        setTimeout(() => {
          uni.navigateBack({
            fail: () => uni.switchTab({ url: '/pages/home/home' }),
          })
        }, 600)
      }
    } else {
      msg.value = body.msg || '登录失败'
    }
  } catch (e) {
    msg.value = '网络异常，请稍后再试'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login { min-height: 100vh; display: flex; align-items: center; justify-content: center; background: #f5f5f5; padding: 40rpx; }
.card { width: 100%; max-width: 640rpx; background: #fff; border-radius: 20rpx; padding: 48rpx 40rpx; box-shadow: 0 8rpx 32rpx rgba(0,0,0,.06); }
.title { display: block; font-size: 40rpx; font-weight: 600; text-align: center; margin-bottom: 40rpx; color: #0f172a; }
.input { height: 88rpx; background: #f1f5f9; border-radius: 12rpx; padding: 0 24rpx; margin-bottom: 24rpx; font-size: 28rpx; }
.btn { background: #0ea5a4; color: #fff; border-radius: 12rpx; font-size: 30rpx; margin-top: 8rpx; }
.hint { display: block; color: #94a3b8; font-size: 22rpx; text-align: center; margin-top: 20rpx; line-height: 1.5; }
.err { display: block; color: #ef4444; font-size: 24rpx; text-align: center; margin-top: 20rpx; }
</style>

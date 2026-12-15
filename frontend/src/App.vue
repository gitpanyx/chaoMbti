<!--
  App.vue - uni-app 应用根组件
  负责：应用生命周期管理 + 全局样式定义 + 自动登录
-->
<script setup>
import { onLaunch, onShow, onHide } from '@dcloudio/uni-app'
import { wxLogin } from '@/utils/auth.js'
import { useAuthStore } from '@/stores/auth.js'

// 应用启动：自动静默登录
onLaunch(async (options) => {
  // 管理后台页面属于独立体系，不执行 C 端静默登录（避免误建游客账号）
  const path = options?.path || ''
  if (path.startsWith('pages/admin')) {
    console.log('[App] 管理后台页面，跳过 C 端自动登录')
    return
  }

  console.log('App Launch — 自动登录中...')
  const authStore = useAuthStore()

  try {
    const result = await wxLogin()
    if (result.success) {
      console.log('[App] 自动登录成功')
      authStore.checkLogin()
    } else {
      console.warn('[App] 自动登录失败，使用离线模式:', result.error)
      // 离线模式：不阻塞应用使用
    }
  } catch (err) {
    console.error('[App] 自动登录异常:', err)
  }
})

// 应用显示（从后台切回前台）
onShow(() => {
  console.log('App Show')
})

// 应用隐藏（切到后台）
onHide(() => {
  console.log('App Hide')
})
</script>

<style lang="scss">
/* 全局样式变量 */
@import 'uni.scss';

/* 页面根元素基础样式 */
page {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  font-size: 28rpx;
  color: $text-color;
  background-color: $bg-color;
}
</style>

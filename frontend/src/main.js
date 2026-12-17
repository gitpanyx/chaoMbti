/**
 * main.js - uni-app 应用入口
 * 创建 Vue SSR 应用实例并注册 Pinia 状态管理
 */

// 微信小程序 Polyfill：TextDecoder（小程序环境缺失）
if (typeof TextDecoder === 'undefined') {
  global.TextDecoder = class TextDecoder {
    decode(uint8Array) {
      let result = ''
      for (let i = 0; i < uint8Array.length; i++) {
        result += String.fromCharCode(uint8Array[i])
      }
      return decodeURIComponent(escape(result))
    }
  }
}

import { createSSRApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'

// 打印本次前端部署（构建）时间，便于确认线上是否已更新到最新版本
// __BUILD_TIME__ 由 vite.config.js 在构建时注入
console.log(`[部署] 本次前端构建时间：${__BUILD_TIME__}`)

/**
 * 创建应用实例
 * @returns {{ app: import('vue').App }} 包含 Vue 应用实例的对象
 */
export function createApp() {
  const app = createSSRApp(App)
  app.use(createPinia())
  return { app }
}

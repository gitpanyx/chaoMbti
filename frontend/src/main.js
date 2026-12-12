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

/**
 * 创建应用实例
 * @returns {{ app: import('vue').App }} 包含 Vue 应用实例的对象
 */
export function createApp() {
  const app = createSSRApp(App)
  app.use(createPinia())
  return { app }
}

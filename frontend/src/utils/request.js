/**
 * request.js - 统一 HTTP 请求封装
 * 所有页面的网络请求统一使用此模块，确保 BASE_URL、Token 注入、错误处理逻辑一致。
 */

/** 正式域名（打包时由 VITE_API_BASE_URL 注入，来自 .env.production） */
const PROD_BASE_URL = import.meta.env.VITE_API_BASE_URL || ''

/** 本地后端地址（微信开发者工具模拟器使用，此时后端与工具在同一台电脑） */
const DEV_BASE_URL = 'http://127.0.0.1:8080'

/**
 * 真机调试用的局域网地址（手机无法访问 127.0.0.1，必须用电脑的局域网 IP）
 * ⚠️ 这里只是占位示例，请在本地按需改成你自己电脑当前的 IPv4（ipconfig 查看，形如 192.168.x.x）。
 * 请勿把真实个人局域网 IP 提交到仓库；如需长期保留，建议改从 VITE_DEV_LAN_URL 等环境变量注入。
 * 并确保：手机与电脑同一 WiFi、后端监听 0.0.0.0:8080、电脑防火墙放行 8080。
 */
const DEV_LAN_BASE_URL = import.meta.env.VITE_DEV_LAN_URL || 'http://192.168.x.x:8080'

/**
 * 解析后端 API 基地址（运行时自动判断，无需手动切换）
 * - 体验版 / 正式版（trial / release）→ 正式域名（未配置则回退本地）
 * - 开发版（develop）：
 *   - 微信开发者工具模拟器（platform=devtools）→ 本机 127.0.0.1
 *   - 真机调试（platform=android/ios）→ 电脑的局域网 IP
 * @returns {string} API 基地址
 */
function resolveBaseUrl() {
  // H5 仅两种形态：本地开发直连本机后端；生产构建返回空串走同域相对路径（Nginx 反代 /api → 后端）
  // #ifdef H5
  return import.meta.env.DEV ? DEV_BASE_URL : ''
  // #endif

  // #ifndef H5
  try {
    const account = typeof wx !== 'undefined' && wx.getAccountInfoSync ? wx.getAccountInfoSync() : null
    const envVersion = account && account.miniProgram ? account.miniProgram.envVersion : ''
    if (envVersion === 'trial' || envVersion === 'release') {
      return PROD_BASE_URL || DEV_BASE_URL
    }
    // develop：区分模拟器与真机
    const platform = (typeof uni !== 'undefined' && uni.getSystemInfoSync)
      ? uni.getSystemInfoSync().platform
      : ''
    if (platform && platform !== 'devtools') {
      return DEV_LAN_BASE_URL || DEV_BASE_URL
    }
  } catch (e) {
    // 忽略，走默认本地
  }
  return DEV_BASE_URL
  // #endif
}

/** 后端 API 基地址 */
export const BASE_URL = resolveBaseUrl()

/** 请求默认超时（毫秒） */
const DEFAULT_TIMEOUT = 10000

/**
 * 通用请求方法
 * @param {string} url    - 请求路径（相对路径自动拼接 BASE_URL；绝对路径直接使用）
 * @param {string} method - HTTP 方法（GET / POST / PUT / DELETE）
 * @param {object} data   - 请求体数据（GET 请求时忽略）
 * @param {object} extraHeader  - 额外请求头（会与默认头合并）
 * @returns {Promise<{ok: boolean, data: any, statusCode: number, error?: string}>}
 */
export function request(url, method = 'GET', data = null, extraHeader = {}) {
  // 从 Pinia auth store 读取 token（若 store 尚未初始化则回退到 Storage）
  let token = ''
  try {
    const { useAuthStore } = require('@/stores/auth.js')
    token = useAuthStore().token || ''
  } catch {
    token = uni.getStorageSync('token') || ''
  }

  const header = {
    'Content-Type': 'application/json',
    ...extraHeader
  }

  if (token) {
    header.Authorization = `Bearer ${token}`
  }

  const fullUrl = /^https?:\/\//i.test(url) ? url : `${BASE_URL}${url}`

  return new Promise((resolve) => {
    uni.request({
      url: fullUrl,
      method: method.toUpperCase(),
      data,
      header,
      timeout: DEFAULT_TIMEOUT,
      success: (res) => {
        resolve({
          ok: true,
          data: res.data,
          statusCode: res.statusCode
        })
      },
      fail: (err) => {
        resolve({
          ok: false,
          error: err.errMsg || '请求失败',
          statusCode: 0
        })
      }
    })
  })
}

export default { BASE_URL, request }

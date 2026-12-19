/**
 * utils/auth.js - 微信小程序自动登录模块
 *
 * 流程：
 *  1. 调用 wx.login() 获取临时 code
 *  2. 发送 code 到后端 /api/v1/wx-login 换取 JWT
 *  3. 存储 token 到 Pinia store（自动持久化）
 *  4. 如果后端不可用则回退到本地存储的旧 token 或离线模式
 *
 * Token 刷新策略：
 *  - 定时检查过期时间（到期前 1 小时自动续期）
 *  - 失败降级：重试 3 次，递增间隔（1s / 3s / 5s）
 */

import { useAuthStore } from '@/stores/auth.js'
import { request, BASE_URL } from '@/utils/request.js'

/** 最大重试次数 */
const MAX_RETRIES = 3
/** 重试间隔（毫秒），指数递增：1s / 3s / 5s */
const RETRY_DELAYS = [1000, 3000, 5000]
/** Token 提前刷新阈值（毫秒），到期前 1 小时刷新 */
const REFRESH_THRESHOLD = 60 * 60 * 1000
/** 刷新检查定时器 ID */
let refreshTimer = null

/**
 * 微信登录：获取 wx.login code → 后端换取 JWT
 * @param {object} options
 * @param {boolean} options.forceRefresh - 是否强制重新登录（忽略已有 token）
 * @returns {Promise<{success: boolean, token?: string, error?: string}>}
 */
export async function wxLogin(options = {}) {
  const authStore = useAuthStore()

  // 已有有效 token 且不强制刷新，直接返回
  if (!options.forceRefresh && authStore.token) {
    if (!isTokenExpired(authStore.token)) {
      return { success: true, token: authStore.token }
    }
  }

  // H5 uses a persistent anonymous account; it never sends a fake code to WeChat.
  // #ifdef H5
  const guestResult = await request('/api/v1/guest-login', 'POST', {
    guest_id: getGuestID()
  })
  if (guestResult.ok && guestResult.data?.token) {
    authStore.setToken(guestResult.data.token)
    startTokenRefreshTimer()
    return { success: true, token: guestResult.data.token, guest: true }
  }
  return {
    success: false,
    error: guestResult.data?.msg || guestResult.error || '游客登录失败'
  }
  // #endif

  // #ifndef H5
  let lastError = null

  for (let attempt = 0; attempt < MAX_RETRIES; attempt++) {
    try {
      // 1. 获取微信临时登录凭证 code
      const code = await getWxCode()
      if (!code) {
        lastError = 'wx.login 失败'
        await delay(RETRY_DELAYS[attempt] || 3000)
        continue
      }

      // 2. 用 code 向后端换取 JWT
      const result = await request('/api/v1/wx-login', 'POST', { code })

      if (result.ok && result.data.token) {
        authStore.setToken(result.data.token)
        startTokenRefreshTimer()
        return { success: true, token: result.data.token }
      }

      lastError = result.error || '后端返回异常'
    } catch (err) {
      lastError = err.message || '请求异常'
    }

    if (attempt < MAX_RETRIES - 1) {
      await delay(RETRY_DELAYS[attempt] || 3000)
    }
  }

  // 所有重试失败 → 尝试使用本地旧 token
  const storedToken = authStore.token
  if (storedToken && !isTokenExpired(storedToken)) {
    return { success: true, token: storedToken }
  }

  // 彻底失败 → 降级离线模式
  authStore.clearToken()
  return { success: false, error: lastError || '自动登录失败' }
  // #endif
}

/**
 * 发送短信验证码
 * @param {string} phone - 手机号
 * @returns {Promise<{success: boolean, debugCode?: string, error?: string}>}
 */
export async function sendSmsCode(phone) {
  const res = await request('/api/v1/sms/send', 'POST', { phone })
  if (res.ok && res.data && res.data.code === 0) {
    // 非生产环境后端会回显验证码，便于联调
    return { success: true, debugCode: res.data.data?.debugCode || '' }
  }
  return { success: false, error: res.data?.msg || res.error || '验证码发送失败' }
}

/**
 * 手机号 + 验证码登录（携带游客 Token 时会把手机号绑定到该游客账号）
 * @param {string} phone - 手机号
 * @param {string} code  - 短信验证码
 * @returns {Promise<{success: boolean, bound?: boolean, error?: string}>}
 */
export async function smsLogin(phone, code) {
  const res = await request('/api/v1/sms/login', 'POST', { phone, code })
  const payload = res.data?.data
  if (res.ok && res.data?.code === 0 && payload?.token) {
    const authStore = useAuthStore()
    authStore.setToken(payload.token)
    if (payload.user) {
      authStore.setUserInfo(payload.user)
    }
    startTokenRefreshTimer()
    return { success: true, bound: !!payload.bound }
  }
  return { success: false, error: res.data?.msg || res.error || '登录失败' }
}

function getGuestID() {
  const storedID = uni.getStorageSync('guest_id')
  if (typeof storedID === 'string' && /^[a-f0-9]{32}$/.test(storedID)) {
    return storedID
  }

  const bytes = new Uint8Array(16)
  const cryptoAPI = typeof globalThis !== 'undefined' ? globalThis.crypto : null
  if (cryptoAPI?.getRandomValues) {
    cryptoAPI.getRandomValues(bytes)
  } else {
    for (let i = 0; i < bytes.length; i++) {
      bytes[i] = Math.floor(Math.random() * 256)
    }
  }
  const guestID = Array.from(bytes, byte => byte.toString(16).padStart(2, '0')).join('')
  uni.setStorageSync('guest_id', guestID)
  return guestID
}

/**
 * 获取微信登录临时凭证 code
 * @returns {Promise<string|null>}
 */
function getWxCode() {
  return new Promise((resolve) => {
    // #ifdef MP-WEIXIN
    wx.login({
      success: (res) => {
        resolve(res.code || null)
      },
      fail: (err) => {
        console.error('[auth] wx.login 失败:', err.errMsg)
        resolve(null)
      }
    })
    // #endif

    // #ifndef MP-WEIXIN
    // 非微信小程序环境（H5 / App），使用 'dev' 作为 code 走模拟登录
    resolve('dev')
    // #endif
  })
}

/**
 * 获取本地存储的 token（同步方法，用于请求拦截器初始化）
 * @returns {string}
 */
export function getToken() {
  const authStore = useAuthStore()
  return authStore.token || ''
}

/**
 * 判断 token 是否已过期
 * 通过解析 JWT payload 中的 exp 字段判断
 * @param {string} token
 * @returns {boolean}
 */
function isTokenExpired(token) {
  if (!token) return true
  try {
    const payloadBase64 = token.split('.')[1]
    if (!payloadBase64) return true
    const payload = JSON.parse(
      // 兼容 uni-app base64 解码
      decodeBase64Url(payloadBase64)
    )
    if (!payload.exp) return false
    return Date.now() >= payload.exp * 1000
  } catch {
    return false // 无法解析时假定未过期
  }
}

/**
 * 解码 Base64 URL Safe 字符串
 */
function decodeBase64Url(str) {
  str = str.replace(/-/g, '+').replace(/_/g, '/')
  while (str.length % 4) {
    str += '='
  }
  return atob(str)
}

/**
 * 刷新 Token（到期前自动调用）
 * @returns {Promise<boolean>}
 */
async function refreshToken() {
  const authStore = useAuthStore()
  if (!authStore.token) return false

  const result = await request(
    '/api/v1/refresh-token',
    'POST'
  )
  if (result.ok && result.data.token) {
    authStore.setToken(result.data.token)
    return true
  }
  return false
}

/**
 * 启动 Token 定时刷新
 * 每隔 30 分钟检查一次，若到期时间 < 1 小时则自动续期
 */
function startTokenRefreshTimer() {
  stopTokenRefreshTimer()
  refreshTimer = setInterval(async () => {
    const authStore = useAuthStore()
    if (!authStore.token) {
      stopTokenRefreshTimer()
      return
    }

    try {
      const payloadBase64 = authStore.token.split('.')[1]
      if (!payloadBase64) return
      const payload = JSON.parse(decodeBase64Url(payloadBase64))
      if (!payload.exp) return

      const expiresIn = payload.exp * 1000 - Date.now()
      if (expiresIn < REFRESH_THRESHOLD) {
        await refreshToken()
      }
    } catch {
      // 静默忽略
    }
  }, 30 * 60 * 1000) // 每 30 分钟检查一次
}

/** 停止 Token 刷新定时器 */
function stopTokenRefreshTimer() {
  if (refreshTimer) {
    clearInterval(refreshTimer)
    refreshTimer = null
  }
}

/** 延迟工具函数 */
function delay(ms) {
  return new Promise((r) => setTimeout(r, ms))
}

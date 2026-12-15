/**
 * 管理后台请求封装：使用独立的管理员 token（与 C 端 token 物理隔离）。
 */
import { BASE_URL } from '@/utils/request.js'

const ADMIN_TOKEN_KEY = 'admin_token'
const ADMIN_INFO_KEY = 'admin_info'

export function getAdminToken() {
  return uni.getStorageSync(ADMIN_TOKEN_KEY) || ''
}

export function setAdminToken(token) {
  uni.setStorageSync(ADMIN_TOKEN_KEY, token)
}

export function clearAdminToken() {
  uni.removeStorageSync(ADMIN_TOKEN_KEY)
}

export function getAdminInfo() {
  return uni.getStorageSync(ADMIN_INFO_KEY) || null
}

export function setAdminInfo(info) {
  uni.setStorageSync(ADMIN_INFO_KEY, info)
}

export function clearAdminInfo() {
  uni.removeStorageSync(ADMIN_INFO_KEY)
}

/** 清除管理员会话（token + 缓存信息），用于 C 端登录态变更时同步失效开发者模式 */
export function clearAdminSession() {
  clearAdminToken()
  clearAdminInfo()
}

// 未登录 / 越权时清 token 并跳回管理员登录页（已在登录页则不重复跳转，避免死循环）
function toLogin() {
  clearAdminToken()
  clearAdminInfo()
  const pages = typeof getCurrentPages === 'function' ? getCurrentPages() : []
  const cur = pages.length ? pages[pages.length - 1].route : ''
  if (cur === 'pages/admin-login/admin-login') return
  uni.redirectTo({ url: '/pages/admin-login/admin-login' })
}

export function adminRequest(url, method = 'GET', data = null) {
  return new Promise((resolve, reject) => {
    uni.request({
      url: `${BASE_URL}${url}`,
      method: method.toUpperCase(),
      data,
      header: { Authorization: `Bearer ${getAdminToken()}` },
      success: (res) => {
        if (res.statusCode === 401 || res.statusCode === 403) {
          toLogin()
          reject(new Error(res.data?.msg || '鉴权失败'))
          return
        }
        resolve(res.data)
      },
      fail: (err) => reject(err),
    })
  })
}

// 静默请求：不跳转登录页，用于权限探测（如开发者模式），仅返回后端响应体
export function adminRequestQuiet(url, method = 'GET', data = null) {
  return new Promise((resolve, reject) => {
    uni.request({
      url: `${BASE_URL}${url}`,
      method: method.toUpperCase(),
      data,
      header: { Authorization: `Bearer ${getAdminToken()}` },
      success: (res) => resolve({ statusCode: res.statusCode, body: res.data }),
      fail: (err) => reject(err),
    })
  })
}

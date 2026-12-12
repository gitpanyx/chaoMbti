/**
 * stores/auth.js - 认证状态管理
 * 统一管理 token、用户信息、登录态，替代分散的 uni.getStorageSync('token') 调用
 */
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useAuthStore = defineStore('auth', () => {
  // ==================== 状态 ====================

  /** JWT Token */
  const token = ref(uni.getStorageSync('token') || '')

  /** 当前用户信息 */
  const userInfo = ref({})

  /** 是否已登录 */
  const loggedIn = ref(!!token.value)

  // ==================== 计算属性 ====================

  /** 截断后的 Token 用于展示 */
  const tokenDisplay = computed(() => {
    return token.value ? token.value.substring(0, 16) + '...' : '无'
  })

  // ==================== 方法 ====================

  /**
   * 设置 Token（同时持久化到 Storage）
   * @param {string} newToken - 新的 JWT Token
   */
  function setToken(newToken) {
    token.value = newToken
    uni.setStorageSync('token', newToken)
    loggedIn.value = true
  }

  /**
   * 清除 Token（同时清除 Storage）
   */
  function clearToken() {
    token.value = ''
    uni.removeStorageSync('token')
    loggedIn.value = false
    userInfo.value = {}
  }

  /**
   * 更新用户信息
   * @param {object} info - 用户信息对象
   */
  function setUserInfo(info) {
    userInfo.value = info
  }

  /**
   * 启动时检查本地是否有已存储的 Token
   * 用于 App 启动时恢复登录态
   */
  function checkLogin() {
    const storedToken = uni.getStorageSync('token')
    if (storedToken) {
      token.value = storedToken
      loggedIn.value = true
    }
  }

  return {
    token,
    userInfo,
    loggedIn,
    tokenDisplay,
    setToken,
    clearToken,
    setUserInfo,
    checkLogin
  }
})

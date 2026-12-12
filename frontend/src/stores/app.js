/**
 * stores/app.js - 全局应用状态管理
 * 管理仪表盘数据、服务状态等跨页面共享的全局配置与数据
 */
import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useAppStore = defineStore('app', () => {
  // ==================== 状态 ====================

  /** 后端服务连接状态文本 */
  const apiStatus = ref('检测中...')

  /** 仪表盘四维统计数据 */
  const stats = ref({
    todayVisits: 0,
    totalUsers: 0,
    totalOrders: 0,
    revenue: '0.00'
  })

  /** 最近活动列表 */
  const recentActivities = ref([])

  // ==================== 方法 ====================

  /**
   * 设置后端服务状态
   * @param {string} status - 状态描述文本
   */
  function setApiStatus(status) {
    apiStatus.value = status
  }

  /**
   * 设置仪表盘统计数据
   * @param {object} newStats - { todayVisits, totalUsers, totalOrders, revenue }
   */
  function setStats(newStats) {
    stats.value = { ...stats.value, ...newStats }
  }

  /**
   * 设置最近活动列表
   * @param {Array} activities - 活动列表
   */
  function setRecentActivities(activities) {
    recentActivities.value = activities
  }

  /**
   * 重置所有全局状态（退出登录时调用）
   */
  function resetAll() {
    apiStatus.value = '检测中...'
    stats.value = { todayVisits: 0, totalUsers: 0, totalOrders: 0, revenue: '0.00' }
    recentActivities.value = []
  }

  return {
    apiStatus,
    stats,
    recentActivities,
    setApiStatus,
    setStats,
    setRecentActivities,
    resetAll
  }
})

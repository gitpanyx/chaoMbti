/**
 * quota.js - AI 每日额度查询
 * 拉取当前身份（登录按用户 / 未登录按 IP）今日剩余额度，用于前端展示。
 */
import { request } from '@/utils/request.js'

/**
 * 获取今日 AI 额度
 * @returns {Promise<null | {used:number, budget:number, remaining:number, degraded:boolean, blocked:boolean, manual:boolean, percent:number}>}
 */
export async function fetchQuota() {
  const res = await request('/api/v1/quota', 'GET')
  if (res.ok && res.data && res.data.code === 0 && res.data.data) {
    const d = res.data.data
    const percent = d.budget > 0 ? Math.min(100, Math.round((d.used / d.budget) * 100)) : 0
    return { ...d, percent }
  }
  return null
}

/**
 * 手动开启/关闭省流（降级）模式
 * @param {boolean} on 是否开启
 * @returns {Promise<boolean>} 是否设置成功
 */
export async function setQuotaDegrade(on) {
  const res = await request('/api/v1/quota/degrade', 'POST', { degrade: !!on })
  return !!(res.ok && res.data && res.data.code === 0)
}

export default { fetchQuota, setQuotaDegrade }

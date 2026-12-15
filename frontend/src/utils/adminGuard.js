/**
 * adminGuard.js - 管理后台入口守卫与菜单定义
 * 仅 PC 可进入；与 C 端完全隔离。
 */
import { getAdminInfo, getAdminToken, adminRequestQuiet } from '@/utils/adminRequest.js'

/** 左侧菜单（key 与权限点对应；soon=true 表示功能开发中占位） */
export const MENU = [
  { key: 'dashboard', label: '概览', perm: 'dashboard' },
  { key: 'users', label: '用户管理', perm: 'user:read' },
  { key: 'usage', label: 'AI 观板', perm: 'usage:read' },
  { key: 'eval', label: 'AI 评测台', perm: 'eval:manage' },
  { key: 'prompts', label: 'AI 提示词', perm: 'content:manage' },
  { key: 'personality', label: 'AI 性格 / 标签', perm: 'content:manage' },
  { key: 'questions', label: '测评题库', perm: 'content:manage' },
  { key: 'topics', label: '话题 / 人设文案', perm: 'content:manage' },
  { key: 'quota', label: '额度策略', perm: 'quota:manage' },
  { key: 'records', label: '测评 / 合盘记录', perm: 'record:read' },
  { key: 'apis', label: '接口管理', perm: 'api:manage' },
  { key: 'admins', label: '管理员账号', perm: 'admin:manage' },
  { key: 'roles', label: '角色权限', perm: 'role:manage' },
]

/** 是否 PC 环境（H5 且视口宽度 >= 992） */
export function isPC() {
  // #ifdef H5
  return typeof window !== 'undefined' && window.innerWidth >= 992
  // #endif
  // #ifndef H5
  return false
  // #endif
}

/** 当前管理员是否拥有某权限 */
export function hasPermission(key) {
  const info = getAdminInfo()
  if (!info) return false
  if (info.role_key === 'super') return true
  return Array.isArray(info.permissions) && info.permissions.includes(key)
}

/** 依据权限过滤出可见菜单（开发中占位项对所有管理员可见） */
export function visibleMenu() {
  return MENU.filter((m) => m.soon || hasPermission(m.perm))
}

/** 是否已建立管理员会话（本地存在管理员 token） */
export function hasAdminSession() {
  return !!getAdminToken()
}

/**
 * 开发者模式入口状态（同步快速判断，用于首屏显隐）。
 * 仅对已授权的管理员可见；C 端用户（无管理员会话/无权限）一律隐藏，不显示登录提示。
 * - 'granted' ：已登录管理员且具备开发者模式权限
 * - 'hidden'  ：无管理员会话，或已登录但无开发者模式权限
 */
export function devEntryState() {
  if (!hasAdminSession()) return 'hidden'
  const info = getAdminInfo()
  if (!info) return 'hidden'
  if (info.role_key === 'super') return 'granted'
  return Array.isArray(info.permissions) && info.permissions.includes('dev:access') ? 'granted' : 'hidden'
}

/**
 * 向后端权威校验开发者模式权限（前置：已存在管理员会话）。
 * 命中 200 且 data.access 为 true 才放行；403/401 或异常均视为无权限。
 */
export async function checkDevAccess() {
  if (!hasAdminSession()) return false
  try {
    const res = await adminRequestQuiet('/api/v1/admin/dev-access')
    return res.statusCode === 200 && res.body && res.body.code === 0 && res.body.data?.access === true
  } catch (e) {
    return false
  }
}

/**
 * 开发者模式页面访问守卫：无权限时提示并返回。
 * 页面 onLoad/onMounted 中调用，返回是否放行。
 */
export async function guardDevPage() {
  if (await checkDevAccess()) return true
  uni.showToast({ title: '无开发者模式权限', icon: 'none' })
  setTimeout(() => {
    uni.navigateBack({ fail: () => uni.switchTab({ url: '/pages/home/home' }) })
  }, 800)
  return false
}

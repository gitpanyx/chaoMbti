/**
 * IP 单一配置源（前端入口）。
 *
 * 真正的数据只有一份：backend/config/ip.config.json。
 * 后端用 go:embed 读它，前端通过 vite 别名 @ip 直接 import 同一个文件。
 * 以后要改 IP 人设 / 话题 / 文案，只改 backend/config/ip.config.json 一处即可。
 */
import ipConfig from '@ip'

/** IP 人设信息（名称、场景名、标语、思考中提示等） */
export const persona = ipConfig.persona

/** 界面通用文案 */
export const ui = ipConfig.ui

/** 全部话题（key / name / desc / placeholder / greeting） */
export const topics = ipConfig.topics

/** 按 key 取话题配置，取不到则回退第一个话题 */
export function topicByKey(key) {
  return topics.find((t) => t.key === key) || topics[0]
}

export default ipConfig

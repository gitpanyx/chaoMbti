import { defineConfig } from 'vite'
import uni from '@dcloudio/vite-plugin-uni'
import path from 'node:path'

// 构建时注入部署时间：每次 build 取本机当前时间，App 启动时打印到控制台
const d = new Date()
const pad = (n) => String(n).padStart(2, '0')
const buildTime = `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`

export default defineConfig({
  plugins: [uni()],
  define: {
    // 全局常量 __BUILD_TIME__，由 main.js 打印
    __BUILD_TIME__: JSON.stringify(buildTime)
  },
  resolve: {
    alias: {
      // IP 单一配置源：前端与后端共用同一份文件 backend/config/ip.config.json
      '@ip': path.resolve(__dirname, '..', 'backend', 'config', 'ip.config.json')
    }
  },
  server: {
    // 允许开发服务器读取项目根目录之外的文件（即上面的 @ip 配置源）
    fs: { allow: ['..'] }
  }
})

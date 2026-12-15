import { defineConfig } from 'vite'
import uni from '@dcloudio/vite-plugin-uni'
import path from 'node:path'

export default defineConfig({
  plugins: [uni()],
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

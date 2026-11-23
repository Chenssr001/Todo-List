import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Vite 在这个项目里只做两件事：
//   1. 开发时把 JSX 现场编译成浏览器能跑的 JS，并提供热更新（HMR）
//   2. 构建时把 src/ 打包压缩成 dist/，交给 Go 的静态文件服务器
//
// 开发服务器跑在 5173，页面里的 /api 请求由它转发到 8080，
// 这样浏览器眼里「页面和接口仍然同源」，登录 Cookie 才能自动带上。
export default defineConfig({
  plugins: [react()],

  server: {
    port: 5173,
    strictPort: true,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: false,
      },
    },
  },

  build: {
    // 产物固定放在 dist/，cmd/web 的默认静态目录就指向这里
    outDir: 'dist',
    emptyOutDir: true,
  },
})

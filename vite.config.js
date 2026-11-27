import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// root 指定「网站根目录」：Vite 从这个文件夹里找 index.html 和资源。
// 约定：html / css / js 全在 frontend/ 里，根目录只留配置和 package.json。
export default defineConfig({
  root: 'frontend',

  // 这个插件让 Vite 认 .jsx 文件：把 JSX 语法翻译成浏览器能跑的 JS。
  // 没有它，浏览器看到 <div> 会直接报语法错误。
  plugins: [react()],

  server: {
    port: 5173, // 固定端口，后面接后端时还要认这个号
    strictPort: true, // 端口被占用就直接报错，不要偷偷换号

    // 代理（proxy）：凡是发往 /api/... 的请求，开发服务器替你转给后端。
    // 这样浏览器只会跟 5173 打交道，不会触发跨域（CORS）拦截。
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8080',
        // 不改写请求头里的 Host。后端不校验它，保持原样更接近真实情况
        changeOrigin: false,
      },
    },
  },
})

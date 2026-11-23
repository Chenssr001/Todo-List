// 应用入口：把 <App /> 挂到 index.html 的 #root 上，并按层加载样式。
// 这是整个前端唯一直接操作 DOM 的地方。

import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'

import App from './App.jsx'

import './styles/01-base.css'
import './styles/02-layout.css'
import './styles/03-components.css'

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <App />
  </StrictMode>,
)

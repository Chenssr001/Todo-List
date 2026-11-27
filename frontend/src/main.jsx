import { createRoot } from 'react-dom/client'

import App from './App.jsx'

// 挂载点还是 index.html 里那个空 div。
// 区别只有一个：这次画进去的不再是手写的标签，而是一个组件。
createRoot(document.getElementById('root')).render(<App />)

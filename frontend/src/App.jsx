import { useEffect, useState } from 'react'

// ---------- 接口层 ----------
// 全项目只有这几行知道「后端长什么样」。
// 组件只管说「我要一份清单」「我要加一条」，不参与拼 URL、查状态码、解析 JSON。

async function request(url, options) {
  const res = await fetch(url, options)

  // fetch 只在网络故障时抛错，404 / 500 都算「收到响应」，必须自己看
  if (!res.ok) throw new Error('HTTP ' + res.status)

  // 204 是「成功但没有正文」（删除常用），硬解析 JSON 会报错
  return res.status === 204 ? null : res.json()
}

function fetchMemos() {
  return request('/api/memos')
}

function createMemo(title) {
  return request('/api/memos', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ title }),
  })
}

// ---------- 组件 ----------

export default function App() {
  const [text, setText] = useState('') // 输入框里正在打的字
  const [items, setItems] = useState([]) // 待办清单，由后端提供
  const [notice, setNotice] = useState('') // 出错时的提示

  // 派生值：不另开一个 state 存「未完成几条」，每次渲染现算。
  const left = items.filter((item) => !item.done).length

  // 页面打开时，问后端要清单（这是「读」）。
  useEffect(() => {
    fetchMemos()
      .then(setItems)
      .catch(() => setNotice('清单加载失败：确认后端在 8080 端口跑着'))
  }, [])

  async function handleKeyDown(event) {
    if (event.key !== 'Enter') return

    const title = text.trim()
    if (!title) return

    try {
      await createMemo(title) // 先写进服务器
      setItems(await fetchMemos()) // 再拉一次全量，以服务端为准
      setText('') // 只有真存进去了才清空输入框
      setNotice('')
    } catch {
      // 失败时保留输入框里的字，别让用户白打一遍
      setNotice('添加失败：确认后端在运行')
    }
  }

  // 改一条：map 遍历，命中就造新对象
  function toggle(id) {
    setItems(
      items.map((item) =>
        item.id === id ? { ...item, done: !item.done } : item,
      ),
    )
  }

  // 删一条：filter 问「谁该留下」，而不是「谁该删掉」
  function remove(id) {
    setItems(items.filter((item) => item.id !== id))
  }

  // 还是 filter，只是换了条件：留下「没完成」的，等于清掉已完成的
  function clearDone() {
    setItems(items.filter((item) => !item.done))
  }

  return (
    <div className="container">
      <div className="card">
        <h1>待办清单</h1>

        {/* 只有出错时才显示这一行 */}
        {notice && <p className="status">{notice}</p>}

        <input
          type="text"
          value={text}
          onChange={(event) => setText(event.target.value)}
          onKeyDown={handleKeyDown}
          placeholder="输入待办事项，按回车添加"
        />

        <ul>
          {items.length === 0 && <li className="empty">还没有待办事项</li>}

          {items.map((item) => (
            <li key={item.id} className={item.done ? 'done' : ''}>
              <input
                type="checkbox"
                checked={item.done}
                onChange={() => toggle(item.id)}
              />
              <span className="text">{item.title}</span>

              {/* type="button" 是防御性的：以后这段放进 <form> 里，
                  不加的话按钮会变成「提交」，顺手把页面刷了 */}
              <button
                type="button"
                className="del-btn"
                onClick={() => remove(item.id)}
                aria-label="删除这条待办"
              >
                ×
              </button>
            </li>
          ))}
        </ul>

        {/* 一条都没有时，统计没有意义，整块不渲染 */}
        {items.length > 0 && (
          <div className="footer">
            <span>
              共 {items.length} 项，未完成 {left} 项
            </span>
            <button type="button" className="clear-btn" onClick={clearDone}>
              清除已完成
            </button>
          </div>
        )}
      </div>
    </div>
  )
}

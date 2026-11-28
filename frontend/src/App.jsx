import { useEffect, useState } from 'react'

// ---------- 接口层 ----------
// 全项目只有这几行知道「后端长什么样」。
// 组件只管说「我要一份清单」「我要加一条」，不参与拼 URL、查状态码、解析 JSON。

async function request(url, options) {
  let res

  try {
    res = await fetch(url, options)
  } catch {
    // 第一种失败：网络层就没通。后端没启动、断网、端口被拦，都走这里。
    throw new Error('连不上后端，确认 go run 还在跑')
  }

  if (!res.ok) {
    // 第二种失败：服务器回应了，但这次操作不成功（400 / 404 / 500 ...）。
    // 后端会把原因放在 {"error": "..."} 里，尽量把它读出来。
    let message = 'HTTP ' + res.status
    try {
      const body = await res.json()
      if (body && body.error) message = body.error
    } catch {
      // 响应体不是 JSON（比如网关返回了一张 HTML 错误页），保留状态码
    }
    throw new Error(message)
  }

  // 204 是「成功但没有正文」（删除成功就是这样），硬解析 JSON 会报错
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

function updateMemo(id, input) {
  return request('/api/memos/' + id, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}

function deleteMemo(id) {
  // DELETE 不需要请求体：删哪一条，路径里已经说清楚了
  return request('/api/memos/' + id, { method: 'DELETE' })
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
      .catch((err) => setNotice('清单加载失败：' + err.message))
  }, [])

  // 写操作的统一流程：先发请求，成功后再拉一次全量。
  // 返回 true / false，调用方靠它决定「要不要清输入框」。
  // 后端数据库一旦变动，前端需要“读”以实现状态同步
  async function run(action) {
    try {
      await action()
      setItems(await fetchMemos()) // 以服务端为准，界面永远等于数据库
      setNotice('')
      return true
    } catch (err) {
      // 直接用错误自己带的原因，不再统一糊一句「确认后端在运行」
      setNotice(err.message)
      return false
    }
  }


  
  async function handleKeyDown(event) {
    if (event.key !== 'Enter') return

    const title = text.trim()
    if (!title) return

    // 只有真存进去了才清空输入框，失败时保留用户打的字
    const ok = await run(() => createMemo(title))
    if (ok) setText('')
  }

  // 勾选：接后端。PUT 是整体替换，所以 title 必须原样带回去
  function toggle(item) {
    return run(() =>
      updateMemo(item.id, { title: item.title, done: !item.done }),
    )
  }

  // 删一条：接后端，成功后再拉全量
  function remove(id) {
    return run(() => deleteMemo(id))
  }

  // 清除已完成：没有「批量删除」接口，只能对每一条发一次 DELETE
  function clearDone() {
    // 先拍快照，再照着名单删。
    // 边循环边看 items 是不行的 —— 删的过程中 items 会被刷新换掉。
    const done = items.filter((item) => item.done)

    return run(async () => {
      for (const item of done) {
        await deleteMemo(item.id)
      }
    })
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
                onChange={() => toggle(item)}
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

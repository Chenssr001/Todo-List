// 待办卡：顶栏、输入区、列表、底部统计。
//
// 它拿到的是「只读数据 + 一组回调」，自己不调接口。
// 列表逐条在这里渲染，不再拆子组件 —— 这一版保持最小。

import { useRef, useState } from 'react'

export default function TodoCard({
  user,
  todos,
  onAdd,
  onToggle,
  onDelete,
  onClearDone,
  onLogout,
}) {
  const [text, setText] = useState('')
  const inputRef = useRef(null)

  // 未完成数量是算出来的，不另存一份状态
  const left = todos.filter((todo) => !todo.done).length

  async function handleSubmit(event) {
    event.preventDefault()

    const title = text.trim()
    if (!title) return

    // 只有真的写进数据库了，才清空输入框
    const ok = await onAdd(title)
    if (ok) {
      setText('')
      inputRef.current?.focus()
    }
  }

  return (
    <div className="card">
      <div className="user-bar">
        <span>
          当前用户：<strong>{user.username}</strong>
        </span>
        <button className="link-btn" type="button" onClick={onLogout}>
          退出登录
        </button>
      </div>

      <h1>待办清单</h1>

      <form className="input-row" onSubmit={handleSubmit}>
        <input
          ref={inputRef}
          type="text"
          value={text}
          onChange={(event) => setText(event.target.value)}
          placeholder="输入待办事项，按回车添加"
          autoComplete="off"
          aria-label="新的待办事项"
        />
        <button className="add-btn" type="submit">
          添加
        </button>
      </form>

      <ul className="list">
        {todos.length === 0 && <li className="empty">还没有待办事项</li>}

        {todos.map((todo) => (
          <li key={todo.id} className={todo.done ? 'item done' : 'item'}>
            <input
              type="checkbox"
              checked={todo.done}
              onChange={() => onToggle(todo)}
            />
            <span className="text">{todo.title}</span>
            <button
              className="del-btn"
              type="button"
              onClick={() => onDelete(todo.id)}
              aria-label="删除这条待办"
            >
              ×
            </button>
          </li>
        ))}
      </ul>

      <div className="footer">
        <span>
          共 {todos.length} 项，未完成 {left} 项
        </span>
        <button className="clear-btn" type="button" onClick={onClearDone}>
          清除已完成
        </button>
      </div>
    </div>
  )
}

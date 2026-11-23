// 应用外壳：状态、动作、条件渲染都在这里。
//
//   user 为 null → 登录 / 注册卡
//   有 user      → 待办卡
//
// 组件只负责「长什么样」，所有请求和状态变化都收在这个文件里。

import { useEffect, useRef, useState } from 'react'

import * as api from './api.js'
import AuthCard from './components/AuthCard.jsx'
import Toast from './components/Toast.jsx'
import TodoCard from './components/TodoCard.jsx'

export default function App() {
  const [user, setUser] = useState(null)
  const [items, setItems] = useState([])
  const [authNotice, setAuthNotice] = useState('')
  const [toast, setToast] = useState('')
  const toastTimer = useRef(null)

  // 启动时问一次「我是谁」。
  // 401 是正常分支（没登录过），不是故障；只有网络错误才需要提示。
  useEffect(() => {
    let alive = true

    api
      .me()
      .then((me) => {
        if (!alive) return
        setUser(me)
        return api.listMemos()
      })
      .then((list) => {
        if (alive && list) setItems(list)
      })
      .catch((err) => {
        if (!alive) return
        if (err.status !== 401) {
          setAuthNotice('无法连接后端：' + err.message)
        }
      })

    return () => {
      alive = false
    }
  }, [])

  // 组件卸载时清掉提示条的定时器
  useEffect(() => {
    return () => clearTimeout(toastTimer.current)
  }, [])

  function notify(message) {
    setToast(message)
    clearTimeout(toastTimer.current)
    toastTimer.current = setTimeout(() => setToast(''), 3000)
  }

  // 重新拉一次全量列表：写操作成功之后，以服务端返回为准
  async function refresh() {
    const list = await api.listMemos()
    setItems(list)
  }

  // 所有写操作的统一兜底：401 回登录卡，其余冒一条提示
  async function run(action) {
    try {
      await action()
      return true
    } catch (err) {
      if (err.status === 401) {
        setUser(null)
        setItems([])
        setAuthNotice('登录已过期，请重新登录')
      } else {
        notify('操作失败：' + err.message)
      }
      return false
    }
  }

  // 登录 / 注册。失败时把错误抛给表单，由表单显示在输入框下方。
  async function submitAuth(mode, values) {
    const nextUser =
      mode === 'register'
        ? await api.register(values.username, values.password)
        : await api.login(values.username, values.password)

    setUser(nextUser)
    setAuthNotice('')
    await run(refresh)
  }

  async function logout() {
    try {
      await api.logout()
    } catch (err) {
      // 网络失败也要清本地：安全优先，别留下上一个人的界面
      if (err.status !== 401) console.error(err)
    }
    setUser(null)
    setItems([])
    setAuthNotice('')
  }

  function addTodo(title) {
    return run(async () => {
      await api.createMemo({ title: title, content: '', done: false })
      await refresh()
    })
  }

  function toggleTodo(todo) {
    run(async () => {
      // PUT 是整体替换，title / content 必须原样带回
      await api.updateMemo(todo.id, {
        title: todo.title,
        content: todo.content,
        done: !todo.done,
      })
      await refresh()
    })
  }

  function deleteTodo(id) {
    run(async () => {
      await api.deleteMemo(id)
      await refresh()
    })
  }

  function clearDone() {
    run(async () => {
      // 先取快照再逐条删：删的过程中 items 会被刷新换掉
      const done = items.filter((todo) => todo.done)
      for (const todo of done) {
        await api.deleteMemo(todo.id)
      }
      await refresh()
    })
  }

  return (
    <div className="container">
      {user ? (
        <TodoCard
          user={user}
          todos={items}
          onAdd={addTodo}
          onToggle={toggleTodo}
          onDelete={deleteTodo}
          onClearDone={clearDone}
          onLogout={logout}
        />
      ) : (
        <AuthCard notice={authNotice} onSubmit={submitAuth} />
      )}

      <Toast message={toast} />
    </div>
  )
}

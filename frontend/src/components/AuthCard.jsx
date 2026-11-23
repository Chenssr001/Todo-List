// 登录 / 注册卡：输入框、模式切换、校验、提交。
//
// 它只管「这张卡」，不知道数据从哪来 ——
// 提交时调用父级传进来的 onSubmit，失败的错误由父级抛出、这里显示。

import { useEffect, useRef, useState } from 'react'

const COPY = {
  login: {
    title: '登录',
    submit: '登录',
    busy: '请稍候…',
    switch: '没有账号？去注册',
  },
  register: {
    title: '注册',
    submit: '注册并登录',
    busy: '请稍候…',
    switch: '已有账号？去登录',
  },
}

export default function AuthCard({ notice, onSubmit }) {
  const [mode, setMode] = useState('login')
  const [values, setValues] = useState({ username: '', password: '', confirm: '' })
  const [error, setError] = useState(notice)
  const [busy, setBusy] = useState(false)

  const usernameRef = useRef(null)
  const isRegister = mode === 'register'
  const copy = COPY[mode]

  // 父级送来的通知（例如「登录已过期」）显示在表单里
  useEffect(() => {
    if (notice) setError(notice)
  }, [notice])

  // 切换模式后把焦点放回用户名
  useEffect(() => {
    usernameRef.current?.focus()
  }, [mode])

  function handleChange(event) {
    const { name, value } = event.target
    setValues((prev) => ({ ...prev, [name]: value }))
  }

  function switchMode() {
    setMode(isRegister ? 'login' : 'register')
    setValues((prev) => ({ ...prev, password: '', confirm: '' }))
    setError('')
  }

  // 前端校验只是「少发一次注定失败的请求」，服务端还会再判一遍
  function checkInput() {
    if (!/^[A-Za-z0-9_]{3,20}$/.test(values.username)) {
      return '用户名需为 3～20 位，只能包含字母、数字、下划线'
    }
    if (Array.from(values.password).length < 8) {
      return '密码至少 8 位'
    }
    if (isRegister && values.password !== values.confirm) {
      return '两次输入的密码不一致'
    }
    return ''
  }

  async function handleSubmit(event) {
    event.preventDefault() // 不拦的话表单会刷新整个页面
    if (busy) return

    const problem = checkInput()
    if (problem) {
      setError(problem)
      return
    }

    setBusy(true)
    setError('')

    try {
      await onSubmit(mode, values)
    } catch (err) {
      // 登录失败的 401 是「密码错了」，不是「会话过期」，所以留在这里显示
      setError(err.message)
      setBusy(false)
    }
  }

  return (
    <div className="card">
      <h1>{copy.title}</h1>

      <form className="auth-form" onSubmit={handleSubmit} noValidate>
        <label className="field">
          <span>用户名</span>
          <input
            ref={usernameRef}
            name="username"
            type="text"
            value={values.username}
            onChange={handleChange}
            autoComplete="username"
            placeholder="3～20 位字母、数字或下划线"
          />
        </label>

        <label className="field">
          <span>密码</span>
          <input
            name="password"
            type="password"
            value={values.password}
            onChange={handleChange}
            autoComplete={isRegister ? 'new-password' : 'current-password'}
            placeholder="至少 8 位"
          />
        </label>

        {isRegister && (
          <label className="field">
            <span>确认密码</span>
            <input
              name="confirm"
              type="password"
              value={values.confirm}
              onChange={handleChange}
              autoComplete="new-password"
              placeholder="再输入一次"
            />
          </label>
        )}

        <p className="form-error" role="alert">
          {error}
        </p>

        <button className="primary-btn" type="submit" disabled={busy}>
          {busy ? copy.busy : copy.submit}
        </button>
      </form>

      <button className="link-btn" type="button" onClick={switchMode}>
        {copy.switch}
      </button>
    </div>
  )
}

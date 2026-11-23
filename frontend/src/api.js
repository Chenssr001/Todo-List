// 接口层：全项目唯一知道「后端地址长什么样」的地方。
//
// 上层只描述「我要什么」，不拼 URL、不管状态码、不解析 JSON。

const MEMO_BASE = '/api/memos'
const AUTH_BASE = '/api/auth'

// 请求失败时抛这个错误：除了 message，还带 HTTP 状态码。
// 上层靠 status 区分「没登录（401）」和「服务器出错（500）」。
class ApiError extends Error {
  constructor(message, status) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

async function request(url, method, body) {
  const res = await fetch(url, {
    method,
    // 登录票在 Cookie 里，不带它后端就不知道你是谁
    credentials: 'same-origin',
    // GET / DELETE 没有请求体，也就不该声明 Content-Type
    headers: body ? { 'Content-Type': 'application/json' } : {},
    body: body ? JSON.stringify(body) : undefined,
  })

  // fetch 不会因为 4xx / 5xx 抛错，必须自己检查
  if (!res.ok) {
    let message = 'HTTP ' + res.status
    try {
      // 后端统一返回 {"error": "..."}，把那句话原样取出来
      message = (await res.json()).error || message
    } catch {
      // 响应体不是 JSON（例如网关的 HTML 错误页），保留默认提示
    }
    throw new ApiError(message, res.status)
  }

  // 204 是「成功但没有响应体」，硬解析 JSON 会报错
  return res.status === 204 ? null : res.json()
}

// ---------- 备忘录接口 ----------

export function listMemos() {
  return request(MEMO_BASE, 'GET')
}

export function createMemo(input) {
  return request(MEMO_BASE, 'POST', input)
}

export function updateMemo(id, input) {
  return request(MEMO_BASE + '/' + id, 'PUT', input)
}

export function deleteMemo(id) {
  return request(MEMO_BASE + '/' + id, 'DELETE')
}

// ---------- 认证接口 ----------

export function register(username, password) {
  return request(AUTH_BASE + '/register', 'POST', { username, password })
}

export function login(username, password) {
  return request(AUTH_BASE + '/login', 'POST', { username, password })
}

export function logout() {
  return request(AUTH_BASE + '/logout', 'POST')
}

// 问后端「我现在是谁」。刷新页面时第一件事就是问它。
export function me() {
  return request(AUTH_BASE + '/me', 'GET')
}

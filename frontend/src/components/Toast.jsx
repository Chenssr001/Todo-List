// 提示条：只负责把 message 显示出来。
// 什么时候出现、什么时候消失，由 App 里的 notify 决定。

export default function Toast({ message }) {
  if (!message) return null

  return (
    <div className="toast" role="status" aria-live="polite">
      {message}
    </div>
  )
}

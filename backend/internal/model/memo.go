// Package model 存放「数据长什么样」的定义。
package model

import "errors"

// Memo 是一条备忘录。
type Memo struct {
	ID      int    `json:"id"`
	UserID  int    `json:"user_id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Done    bool   `json:"done"`
}

// MemoInput 是客户端提交上来的内容。
// 注意：这里绝对不能加 user_id。 归属只能由服务端根据登录会话决定 —— 如果客户端能自己填 user_id，它就能把备忘录写进别人的账户里。
type MemoInput struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Done    bool   `json:"done"`
}

// ErrNotFound 表示「这条备忘录不存在」。
// 对「别人的备忘录」，我们也返回这个错误 →
// 接口层统一回 404，不告诉对方「这个 id 其实存在」。
var ErrNotFound = errors.New("备忘录不存在")

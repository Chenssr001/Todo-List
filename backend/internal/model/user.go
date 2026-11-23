package model

import "errors"

// User 是「存进数据库里的用户」，带着密码哈希。
//
// PasswordHash 的 json 标签写成 "-"：任何情况下都不会被编码成 JSON。
// 这是最后一道保险 —— 就算哪天有人顺手写了一句 writeJSON(w, user)，
// 客户端也拿不到哈希。真正发给前端的类型是下面的 PublicUser。
type User struct {
	ID           int    `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	CreatedAt    string `json:"created_at"`
}

// PublicUser 是「可以发给前端的用户」：只有编号和名字。
type PublicUser struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

// Public 把内部用户裁成公开用户。
func (u User) Public() PublicUser {
	return PublicUser{ID: u.ID, Username: u.Username}
}

// RegisterInput 是注册请求体。
type RegisterInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginInput 是登录请求体。
type LoginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// 下面四个是「业务结果」类的哨兵错误，接口层靠 errors.Is 分辨它们：
//	ErrUserExists   → 409（注册时重名）
//	ErrUserNotFound → 登录时统一翻译成 401，不暴露「这个用户不存在」
//	ErrInvalidCredentials → 401（密码错）
//	ErrSessionInvalid     → 401（没票 / 票过期）
var (
	ErrUserExists         = errors.New("用户名已存在")
	ErrUserNotFound       = errors.New("用户不存在")
	ErrInvalidCredentials = errors.New("用户名或密码错误")
	ErrSessionInvalid     = errors.New("登录已过期")
)

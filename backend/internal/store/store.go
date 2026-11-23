// Package store 负责「数据存在哪里、怎么增删改查」。
//「三个接口」：
//	MemoStore     备忘录的增删改查（每个方法都要带上 userID）
//	UserStore     用户的注册与查询
//	SessionStore  登录会话（票）的签发与校验
package store

import (
	"errors"
	"time"

	"memoapi/internal/model"
)

// ErrInternal 表示「存储层自己出了故障」：SQL 执行失败、磁盘满了……
// 它和 model.ErrNotFound 是两类完全不同的错误：
//   - ErrNotFound   → 接口层翻译成 404（客户端请求了一个不存在的东西）
//   - ErrInternal   → 接口层翻译成 500（服务端的错，要写日志排查）
var ErrInternal = errors.New("存储内部错误")

// MemoStore 是「备忘录存储」的全部要求。
type MemoStore interface {
	List(userID int) ([]model.Memo, error)
	Get(userID, id int) (model.Memo, error)
	Create(userID int, in model.MemoInput) (model.Memo, error)
	Update(userID, id int, in model.MemoInput) (model.Memo, error)
	Delete(userID, id int) (bool, error)
}

// UserStore 是「用户存储」的全部要求。注意 CreateUser 收的是「已经算好的密码哈希」，不是明文密码。哈希这件事属于接口层（HTTP 世界的规矩），存储层只负责把字符串存进去。
type UserStore interface {
	CreateUser(username, passwordHash string) (model.User, error)
	UserByName(username string) (model.User, error)
	UserByID(id int) (model.User, error)
}

// SessionStore 是「登录会话」的全部要求。
// 会话可以理解成一张票：登录时发一张，之后每次请求带着它来。票存哪儿由实现决定 —— 本项目存在 SQLite 的 sessions 表里， 所以服务重启后登录状态还在。
type SessionStore interface {
	// CreateSession 给某个用户签发一张新票，ttl 是有效期。
	CreateSession(userID int, ttl time.Duration) (token string, err error)

	// SessionUser 用票换人。票不存在或过期时返回 model.ErrSessionInvalid。
	SessionUser(token string) (model.PublicUser, error)

	// DeleteSession 让一张票立刻作废（退出登录）。
	DeleteSession(token string) error
}

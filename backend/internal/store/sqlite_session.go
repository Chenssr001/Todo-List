package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"memoapi/internal/model"
)

// 本文件是会话部分的 SQLite 实现。

// CreateSession 给用户签发一张新票。票号是 32 字节的随机数，不是用户编号。
func (s *SQLiteStore) CreateSession(userID int, ttl time.Duration) (string, error) {
	token, err := newToken()
	if err != nil {
		return "", err
	}

	now := time.Now()
	// 顺手清掉已经过期的票，免得表越来越大。
	if _, err := s.db.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, now.Unix()); err != nil {
		return "", fmt.Errorf("%w: 清理过期会话失败: %v", ErrInternal, err)
	}

	const q = `INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`
	if _, err := s.db.Exec(q, token, userID, now.Add(ttl).Unix()); err != nil {
		return "", fmt.Errorf("%w: 创建会话失败: %v", ErrInternal, err)
	}
	return token, nil
}

// SessionUser 用票换人。一条 SQL 同时完成两件事：查票、连表拿用户信息。返回 model.PublicUser（不带哈希），这样上下文里不会流窜敏感字段。
func (s *SQLiteStore) SessionUser(token string) (model.PublicUser, error) {
	const q = `SELECT u.id, u.username
	           FROM sessions s
	           JOIN users u ON u.id = s.user_id
	           WHERE s.token = ? AND s.expires_at > ?`

	var u model.PublicUser
	err := s.db.QueryRow(q, token, time.Now().Unix()).Scan(&u.ID, &u.Username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// 票不存在，或者已经过期 —— 对客户端来说是同一件事：请重新登录。
			return model.PublicUser{}, model.ErrSessionInvalid
		}
		return model.PublicUser{}, fmt.Errorf("%w: 查询会话失败: %v", ErrInternal, err)
	}
	return u, nil
}

// DeleteSession 删掉一张票（退出登录）。
func (s *SQLiteStore) DeleteSession(token string) error {
	if _, err := s.db.Exec(`DELETE FROM sessions WHERE token = ?`, token); err != nil {
		return fmt.Errorf("%w: 删除会话失败: %v", ErrInternal, err)
	}
	return nil
}

// newToken 生成一个 URL 安全的随机票号。
func newToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("生成会话编号失败: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

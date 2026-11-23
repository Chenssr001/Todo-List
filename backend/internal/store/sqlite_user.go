package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"memoapi/internal/model"
)

// 本文件是用户部分的 SQLite 实现。

// CreateUser 插入一个新用户。唯一性检查交给数据库的 UNIQUE 约束，而不是「先查一次再插入」：
func (s *SQLiteStore) CreateUser(username, passwordHash string) (model.User, error) {
	const q = `INSERT INTO users (username, password_hash) VALUES (?, ?)`

	res, err := s.db.Exec(q, username, passwordHash)
	if err != nil {
		if isUniqueViolation(err) {
			return model.User{}, model.ErrUserExists
		}
		return model.User{}, fmt.Errorf("%w: 创建用户失败: %v", ErrInternal, err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return model.User{}, fmt.Errorf("%w: 获取用户编号失败: %v", ErrInternal, err)
	}
	return s.UserByID(int(id))
}

// UserByName 按用户名查人（登录时用）。username 列声明了 COLLATE NOCASE，所以这里的 = 比较天然不区分大小写。
func (s *SQLiteStore) UserByName(username string) (model.User, error) {
	const q = `SELECT id, username, password_hash, created_at
	           FROM users WHERE username = ?`
	return scanUser(s.db.QueryRow(q, username))
}

// UserByID 按编号查人。
func (s *SQLiteStore) UserByID(id int) (model.User, error) {
	const q = `SELECT id, username, password_hash, created_at
	           FROM users WHERE id = ?`
	return scanUser(s.db.QueryRow(q, id))
}

func scanUser(row scannable) (model.User, error) {
	var u model.User
	if err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, model.ErrUserNotFound
		}
		return model.User{}, fmt.Errorf("%w: 读取用户失败: %v", ErrInternal, err)
	}
	return u, nil
}

// isUniqueViolation 判断错误是不是「唯一约束被撞了」。
// modernc.org/sqlite 返回的错误文本大致是：
//	constraint failed: UNIQUE constraint failed: users.username (2067)
// 标准库没有给这种错误定义专门的类型，所以只能看文本。
// 这是驱动相关的写法，换数据库时这一小段要跟着换。
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "UNIQUE constraint failed") ||
		strings.Contains(err.Error(), "constraint failed: UNIQUE")
}

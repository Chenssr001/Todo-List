// Package store 负责和数据库打交道：打开、建表、增删改查。
//
// 它只知道 SQL，不知道 HTTP —— 所以这个包里永远不会出现 c.JSON、
// 状态码、请求头。反过来，api 包也不写一行 SQL。
package store

import (
	"database/sql"

	// 空导入：只为触发驱动的 init()，把 "sqlite" 这个名字注册进 database/sql
	_ "modernc.org/sqlite"
)

// 建表语句。IF NOT EXISTS 保证重复执行是安全的（幂等，idempotent）：
// 表已经在了就跳过，不会报错，所以你重启一百次也没事。
//
// 拆成数组，一条语句执行一次。虽然有些驱动支持一次跑多条，
// 但一条条来最保险 —— 出错时能直接看出是哪条挂了。
var schema = []string{
	`CREATE TABLE IF NOT EXISTS memos (
		id    INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT    NOT NULL,
		done  INTEGER NOT NULL DEFAULT 0
	)`,

	// 用户表。password_hash 存的是 bcrypt 算出来的哈希，不是明文密码。
	// COLLATE NOCASE + UNIQUE：数据库层面就保证 Alice 和 alice 是同一个用户名。
	`CREATE TABLE IF NOT EXISTS users (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		username      TEXT    NOT NULL COLLATE NOCASE UNIQUE,
		password_hash TEXT    NOT NULL,
		created_at    TEXT    NOT NULL DEFAULT (datetime('now'))
	)`,

	// 会话表（登录票）。token 是服务端生成的随机串，
	// 客户端只拿到这个串，看不到用户编号。
	`CREATE TABLE IF NOT EXISTS sessions (
		token      TEXT    PRIMARY KEY,
		user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
		expires_at INTEGER NOT NULL
	)`,

	// 清理过期会话要按时间查，建个索引
	`CREATE INDEX IF NOT EXISTS idx_sessions_expires ON sessions (expires_at)`,
}

// Open 打开数据库文件并确保表已建好。
// 路径由调用方传进来，这个包不关心文件该放在哪。
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	// sql.Open 只是准备好一个连接池，并没有真的碰文件。
	// Ping 才会真正建立连接 —— 路径写错、目录没权限，都在这一步暴露。
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	// 建表。表已经存在时，这些语句什么也不做。
	for _, stmt := range schema {
		if _, err := db.Exec(stmt); err != nil {
			db.Close()
			return nil, err
		}
	}

	return db, nil
}

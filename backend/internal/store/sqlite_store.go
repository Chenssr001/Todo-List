package store

import (
	"database/sql"
	_ "embed"
	"fmt"
	"log"
	"os"
	"path/filepath"

	// 下划线导入：只为执行驱动包的 init()。
	// 它在 init 里把自己注册进 database/sql，注册名叫 "sqlite"。
	_ "modernc.org/sqlite"
)

// schemaSQL 是编译期就嵌进可执行文件的建表脚本。
//
// go:embed 的好处：程序发给别人时不用额外带一个 .sql 文件，
// 也不会因为「在哪个目录启动」而找不到脚本。
// 代价：改完 schema.sql 必须重新编译（go run 会重新编译，所以感觉不到）。
//
//go:embed schema.sql
var schemaSQL string

// SQLiteStore 是「一个类型，三顶帽子」：
// 它同时实现了 MemoStore、UserStore、SessionStore 三个接口。
//
// 三个接口共用一个 *sql.DB 连接池，因为它们本来就在同一个数据库文件里。
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore 打开（不存在则创建）数据库文件，并把表结构准备好。
func NewSQLiteStore(path string) (*SQLiteStore, error) {
	// SQLite 不会自动创建目录，这一步得我们自己来。
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	// SQLite 同一时刻只允许一个写操作。
	// 单实例小应用把连接数限成 1，最简单，也不会撞上 "database is locked"。
	db.SetMaxOpenConns(1)

	// sql.Open 是懒加载的：第一次执行语句时才真正连库。
	// 先 Ping 一下，配置错了好尽早报出来。
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	// 三条常用的 PRAGMA：
	//   journal_mode=WAL        读写不互相阻塞
	//   foreign_keys=ON         打开外键检查（SQLite 默认是关的！）
	//   busy_timeout=5000       被锁住时最多等 5 秒，而不是立刻报错
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA foreign_keys=ON",
		"PRAGMA busy_timeout=5000",
	} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("执行 %s 失败: %w", pragma, err)
		}
	}

	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("建表失败: %w", err)
	}

	log.Printf("SQLite 数据库已就绪: %s", path)
	return &SQLiteStore{db: db}, nil
}

// Close 关闭连接池。main 里用 defer 调用它。
func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

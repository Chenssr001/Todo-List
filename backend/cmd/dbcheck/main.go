// Command dbcheck 是一个「直接看数据库里存了什么」的小工具。
//
// 它和 cmd/server 是两个独立的可执行程序，但共用 internal/ 里的代码。
//
// 用法（在 backend 目录下）：
//
//	go run ./cmd/dbcheck
//	go run ./cmd/dbcheck -db data/memos.db
package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"text/tabwriter"

	_ "modernc.org/sqlite"
)

func main() {
	dbPath := flag.String("db", filepath.Join("data", "memos.db"), "SQLite 数据库文件路径")
	flag.Parse()

	if _, err := os.Stat(*dbPath); err != nil {
		log.Fatalf("打不开数据库文件 %s：%v", *dbPath, err)
	}

	// 只读方式打开：加 mode=ro，保证这个小工具绝不会改坏数据。
	db, err := sql.Open("sqlite", *dbPath+"?mode=ro")
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	defer db.Close()

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	printUsers(db, w)
	fmt.Fprintln(w)
	printMemos(db, w)
	fmt.Fprintln(w)
	printSessions(db, w)

	// 先 flush 再打印最后一行：tabwriter 是带缓冲的，
	// 不先刷出去，最后一行会插到表格中间。
	w.Flush()

	fmt.Printf("\n数据来自 %s\n", *dbPath)
}

func printUsers(db *sql.DB, w *tabwriter.Writer) {
	fmt.Fprintln(w, "== users（密码哈希不会打印） ==")
	fmt.Fprintln(w, "id\tusername\tcreated_at")

	rows, err := db.Query(`SELECT id, username, created_at FROM users ORDER BY id`)
	if err != nil {
		fmt.Fprintf(w, "查询失败: %v（表可能还不存在，先启动一次 server）\n", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var (
			id        int
			username  string
			createdAt string
		)
		if err := rows.Scan(&id, &username, &createdAt); err != nil {
			log.Fatalf("读取用户失败: %v", err)
		}
		fmt.Fprintf(w, "%d\t%s\t%s\n", id, username, createdAt)
	}
}

func printMemos(db *sql.DB, w *tabwriter.Writer) {
	fmt.Fprintln(w, "== memos ==")
	fmt.Fprintln(w, "id\tuser_id\tusername\ttitle\tdone")

	rows, err := db.Query(`SELECT m.id, m.user_id, u.username, m.title, m.done
	                       FROM memos m JOIN users u ON u.id = m.user_id
	                       ORDER BY m.id`)
	if err != nil {
		fmt.Fprintf(w, "查询失败: %v\n", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var (
			id       int
			userID   int
			username string
			title    string
			done     int
		)
		if err := rows.Scan(&id, &userID, &username, &title, &done); err != nil {
			log.Fatalf("读取备忘录失败: %v", err)
		}
		fmt.Fprintf(w, "%d\t%d\t%s\t%s\t%v\n", id, userID, username, title, done != 0)
	}
}

func printSessions(db *sql.DB, w *tabwriter.Writer) {
	fmt.Fprintln(w, "== sessions（只显示票号的长度，票本身不打印） ==")
	fmt.Fprintln(w, "user_id\ttoken_len\texpires_at")

	rows, err := db.Query(`SELECT user_id, length(token), expires_at FROM sessions ORDER BY user_id`)
	if err != nil {
		fmt.Fprintf(w, "查询失败: %v\n", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var (
			userID    int
			tokenLen  int
			expiresAt int64
		)
		if err := rows.Scan(&userID, &tokenLen, &expiresAt); err != nil {
			log.Fatalf("读取会话失败: %v", err)
		}
		fmt.Fprintf(w, "%d\t%d\t%d\n", userID, tokenLen, expiresAt)
	}
}

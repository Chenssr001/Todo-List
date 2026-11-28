// 后端入口。这里只做「装配」：打开数据库，装好路由，然后开始监听。
// 具体的业务代码在 internal/ 里。
package main

import (
	"log"

	"todoapi/internal/api"
	"todoapi/internal/store"
)

// 数据库文件放在「运行 go run 的那个目录」里，也就是 backend/todo.db
const dbPath = "todo.db"

// 只监听本机回环地址，不对局域网开放。
const addr = "127.0.0.1:8080"

func main() {
	// 1. 打开数据库（顺带建表）
	db, err := store.Open(dbPath)
	if err != nil {
		log.Fatal("数据库打不开：", err)
	}
	defer db.Close()

	// 2. 把每张表的行数打出来。这既是自检（表没建好会报 no such table），
	//    也方便你看数据现在长什么样。
	for _, table := range []string{"memos", "users", "sessions"} {
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
			log.Fatalf("查 %s 的记录数失败：%v", table, err)
		}
		log.Printf("数据库就绪：表 %s 现有 %d 条", table, n)
	}

	// 3. 起服务
	log.Println("后端已启动：http://" + addr)
	if err := api.NewServer(db).Router().Run(addr); err != nil {
		log.Fatal(err)
	}
}

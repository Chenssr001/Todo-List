// Command server 是程序入口。
//
// 和 net/http 版相比，main.go 只改了两处：
//  1. server.Routes() 换成了 server.Router()，返回 *gin.Engine
//  2. http.ListenAndServe 换成了 router.Run
//
// 装配的三顶帽子、环境变量、数据库路径，全都没动。
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"memoapi/internal/api"
	"memoapi/internal/store"
)

func main() {
	addr := envOr("MEMO_ADDR", "127.0.0.1:8080")
	dbPath := envOr("MEMO_DB", filepath.Join("data", "memos.db"))

	// 同一个对象，同时满足 MemoStore / UserStore / SessionStore。
	st, err := store.NewSQLiteStore(dbPath)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	defer func() {
		if err := st.Close(); err != nil {
			log.Printf("关闭数据库时出错: %v", err)
		}
	}()

	// 把同一个 st 传三次，每次只暴露一顶帽子：
	//   api 层拿到的 memos 只能操作备忘录，users 只能操作账号，
	//   sessions 只能操作会话。它想越界也没有方法可调。
	server := api.NewServer(st, st, st)

	// Gin 默认是 debug 模式：启动时打印整张路由表。
	// 想看那张表就把这一行注释掉。
	gin.SetMode(gin.ReleaseMode)

	fmt.Printf("备忘录 API（登录注册版 / Gin）已启动: http://%s/api/health\n", addr)
	fmt.Printf("数据库文件: %s\n", dbPath)
	fmt.Println("前端页面: 另开一个终端执行 go run ./cmd/web，然后打开 http://127.0.0.1:8081")

	// Run 内部就是 http.ListenAndServe(addr, engine)，只是多打一行日志。
	if err := server.Router().Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Command web 是「前端的门房」：
//
//  1. 把 frontend/dist/ 里的静态页面发给浏览器（Vite 的构建产物）
//  2. 把 /api/ 开头的请求原样转给后端 server
//
// 这一版从 net/http 换成了 Gin，但两件事没变：
// 页面和接口仍然跑在同一个地址上（同源），Cookie 才会自动带上。
//
// 用法（在 backend-gin 目录下）：
//
//	go run ./cmd/server   # 先起后端 127.0.0.1:8080
//	go run ./cmd/web      # 再起前端 127.0.0.1:8081
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8081", "前端监听地址")
	dir := flag.String("dir", "../frontend/dist", "前端静态目录（Vite 构建产物）")
	apiAddr := flag.String("api", "http://127.0.0.1:8080", "后端 API 地址")
	flag.Parse()

	target, err := url.Parse(*apiAddr)
	if err != nil || target.Scheme == "" || target.Host == "" {
		log.Fatalf("后端地址不合法: %q", *apiAddr)
	}

	root := resolveDir(*dir)

	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		// 后端没起来时，别让浏览器干等，给一句能读懂的话。
		log.Printf("转发 %s 失败: %v", r.URL.Path, err)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprintf(w, `{"error":"后端 API 没响应（%s），请先启动 server"}`, *apiAddr)
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Logger())

	// 静态页面没有一条「固定路由」，所以不用 GET("/") 一条条注册，
	// 而是交给 NoRoute：凡是没匹配到 /api/* 的请求，都当文件去磁盘找。
	// noCache 和 FileServer 都是 net/http 的 Handler，用 gin.WrapH 套一下即可。
	r.NoRoute(noCache(), gin.WrapH(http.FileServer(http.Dir(root))))

	// 反向代理不是 Gin 的强项，httputil 原样保留，只是换成 Gin 的路由来挂。
	// /api/*path 里的 * 是「兜住后面所有段」，path 会带上开头的斜杠。
	r.Any("/api/*path", gin.WrapH(proxy))

	// 这里特意不用 r.Run(addr)，而是自己造 http.Server：
	// 为的是保留 ReadHeaderTimeout，顺便证明 gin.Engine 就是一个 http.Handler。
	srv := &http.Server{
		Addr:              *addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	fmt.Printf("前端已启动: http://%s\n", *addr)
	fmt.Printf("静态目录  : %s\n", root)
	fmt.Printf("API 转发  : %s/api/*  →  %s/api/*\n", *addr, target)
	fmt.Println("提示      : 记得另一个终端里先跑 go run ./cmd/server")

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("前端服务启动失败: %v", err)
	}
}

// resolveDir 找到真正的静态目录。
//
// 在 backend-gin 目录下运行时，"../frontend/dist" 是对的；
// 在项目根目录下运行时，"frontend/dist" 才是对的。
// 多试几个，省得每换一个终端就报「找不到目录」。
// 最后的 "frontend" 是兜底：直接指定源码目录时至少还能看到 index.html。
func resolveDir(dir string) string {
	candidates := []string{dir}
	if !filepath.IsAbs(dir) {
		candidates = append(candidates, "frontend/dist", "frontend")
	}

	for _, c := range candidates {
		root, err := filepath.Abs(c)
		if err != nil {
			continue
		}
		if info, err := os.Stat(root); err == nil && info.IsDir() {
			return root
		}
	}

	abs, _ := filepath.Abs(dir)
	log.Fatalf("找不到静态目录 %s（请在 backend-gin 目录下运行，或用 -dir 指定）", abs)
	return ""
}

// noCache 关掉静态资源缓存，避免改完 HTML 还看到旧页面。
func noCache() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	}
}

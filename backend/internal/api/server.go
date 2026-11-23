// Package api 是接口层：负责和 HTTP 打交道。
package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"memoapi/internal/store"
)

const (
	// 票放在哪个 Cookie 里。
	// 名字带项目前缀是有原因的：127.0.0.1 上的 Cookie 不区分端口，
	// 你机器上别的本地项目如果也叫 sid，两边会互相覆盖。
	sessionCookieName = "memo_sid"

	// 一张票的有效期。登录后 7 天内不用重新登录。
	sessionTTL = 7 * 24 * time.Hour
)

// Server 持有它需要的一切依赖。
//
// 三个字段都是接口，所以 api 包不知道底下是 SQLite 还是别的东西。
// 构造时把同一个 *store.SQLiteStore 传三次，就得到「三顶帽子」。
type Server struct {
	memos    store.MemoStore
	users    store.UserStore
	sessions store.SessionStore
}

// NewServer 是构造函数，三个参数都是接口类型。
func NewServer(memos store.MemoStore, users store.UserStore, sessions store.SessionStore) *Server {
	return &Server{memos: memos, users: users, sessions: sessions}
}

// Router 把所有路由集中注册在一个地方，返回一台配置好的 Gin 引擎。
//
// 本版的路由分两层：
//   - 公开：健康检查、注册、登录、退出
//   - 要登录：/api/auth/me、以及全部 /api/memos/*
//
// 要登录的那几条不再逐条包一层，而是把 RequireAuth 挂在分组上：
// 组里的每条路由都会先过它。这就是 Gin 的「分组（Group）」。
func (s *Server) Router() *gin.Engine {
	r := gin.New()

	// 洋葱模型：Logger 在最外层，请求进出的耗时它都看得见；
	// Recovery 在里层，兜住 panic 之后，Logger 还能正常记下这条 500。
	r.Use(gin.Logger(), Recovery())

	api := r.Group("/api")

	// ---------- 公开路由 ----------
	api.GET("/health", s.handleHealth)

	auth := api.Group("/auth")
	{
		auth.POST("/register", s.handleRegister)
		auth.POST("/login", s.handleLogin)
		// 退出登录不强制要求「票有效」：票已经过期了也应该能清 Cookie。
		auth.POST("/logout", s.handleLogout)
	}

	// ---------- 要登录的路由 ----------
	auth.GET("/me", s.RequireAuth(), s.handleMe)

	memos := api.Group("/memos", s.RequireAuth())
	{
		memos.GET("", s.handleList)
		memos.GET("/:id", s.handleGet)
		memos.POST("", s.handleCreate)
		memos.PUT("/:id", s.handleUpdate)
		memos.DELETE("/:id", s.handleDelete)
	}

	return r
}

// handleHealth 不需要登录：健康检查是给运维/监控用的。
func (s *Server) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

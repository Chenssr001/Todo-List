// Package api 是接口层：负责和 HTTP 打交道。
//
// 它的三件事：读请求（参数、请求体）、调用 store、写响应（状态码、JSON）。
// 它不写 SQL —— 那些都在 store 包里。
package api

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

// Server 持有它需要的一切依赖。
//
// 现在只有一个：数据库连接池。以后加了登录，会多出会话相关的东西。
type Server struct {
	db *sql.DB
}

// NewServer 是构造函数：把依赖装进来。
func NewServer(db *sql.DB) *Server {
	return &Server{db: db}
}

// Router 把所有路由集中注册在一个地方。
// 想找「这个地址归谁管」，只看这一个函数就够了。
func (s *Server) Router() *gin.Engine {
	// gin.Default() 自带 Logger（请求日志）和 Recovery（panic 兜底）两个中间件
	r := gin.Default()

	api := r.Group("/api")
	{
		api.GET("/health", s.handleHealth)

		api.GET("/memos", s.handleList)
		api.POST("/memos", s.handleCreate)
		api.PUT("/memos/:id", s.handleUpdate)
		api.DELETE("/memos/:id", s.handleDelete)
	}

	return r
}

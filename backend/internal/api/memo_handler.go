// 备忘录的五个处理函数。每个都是 (*Server) 的方法，
// 所以它们能通过 s.db 拿到数据库。
package api

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"todoapi/internal/model"
	"todoapi/internal/store"
)

// handleHealth 健康检查：不需要登录，不查数据，只回答「我在不在」。
func (s *Server) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// handleList 返回全部待办。
func (s *Server) handleList(c *gin.Context) {
	list, err := store.List(s.db)
	if err != nil {
		// 内部细节只写进服务端日志，不发给客户端
		log.Printf("查询待办失败：%v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	c.JSON(http.StatusOK, list)
}

// handleCreate 新增一条。成功回 201。
func (s *Server) handleCreate(c *gin.Context) {
	var in model.MemoInput
	if !bindInput(c, &in) {
		return
	}

	memo, err := store.Create(s.db, in.Title)
	if err != nil {
		log.Printf("插入待办失败：%v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	c.JSON(http.StatusCreated, memo)
}

// handleUpdate 改一条。PUT 是整体替换，title 和 done 都要带回来。
func (s *Server) handleUpdate(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var in model.MemoInput
	if !bindInput(c, &in) {
		return
	}

	memo, found, err := store.Update(s.db, id, in)
	if err != nil {
		log.Printf("更新待办失败：%v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	if !found {
		writeError(c, http.StatusNotFound, "没有这条待办")
		return
	}

	c.JSON(http.StatusOK, memo)
}

// handleDelete 删一条。成功回 204（没有正文）。
func (s *Server) handleDelete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	found, err := store.Delete(s.db, id)
	if err != nil {
		log.Printf("删除待办失败：%v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	if !found {
		writeError(c, http.StatusNotFound, "没有这条待办")
		return
	}

	c.Status(http.StatusNoContent)
}

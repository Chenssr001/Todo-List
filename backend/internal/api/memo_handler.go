package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"memoapi/internal/model"
	"memoapi/internal/store"
)

// ---------- 备忘录的五个处理函数 ----------

// handleList 只返回「当前登录用户」的备忘录。
// 注意 user.ID 的来源：它来自 RequireAuth 从会话里查出来的人，
// 不是客户端在 URL 或请求体里传的。这是「归属不可伪造」的关键。
func (s *Server) handleList(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "请先登录")
		return
	}

	memos, err := s.memos.List(user.ID)
	if err != nil {
		s.writeStoreError(c, err, 0)
		return
	}
	c.JSON(http.StatusOK, memos)
}

func (s *Server) handleGet(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "请先登录")
		return
	}
	id, ok := memoID(c)
	if !ok {
		return
	}

	memo, err := s.memos.Get(user.ID, id)
	if err != nil {
		s.writeStoreError(c, err, id)
		return
	}
	c.JSON(http.StatusOK, memo)
}

func (s *Server) handleCreate(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "请先登录")
		return
	}
	in, ok := decodeInput(c)
	if !ok {
		return
	}

	memo, err := s.memos.Create(user.ID, in)
	if err != nil {
		s.writeStoreError(c, err, 0)
		return
	}
	c.JSON(http.StatusCreated, memo)
}

func (s *Server) handleUpdate(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "请先登录")
		return
	}
	id, ok := memoID(c)
	if !ok {
		return
	}
	in, ok := decodeInput(c)
	if !ok {
		return
	}

	memo, err := s.memos.Update(user.ID, id, in)
	if err != nil {
		s.writeStoreError(c, err, id)
		return
	}
	c.JSON(http.StatusOK, memo)
}

func (s *Server) handleDelete(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "请先登录")
		return
	}
	id, ok := memoID(c)
	if !ok {
		return
	}

	deleted, err := s.memos.Delete(user.ID, id)
	if err != nil {
		s.writeStoreError(c, err, 0)
		return
	}
	if !deleted {
		// 别人的备忘录也走这里：对外一律「没有这条」，不暴露它存在。
		writeError(c, http.StatusNotFound, notFoundMsg(id))
		return
	}
	c.Status(http.StatusNoContent)
}

// ---------- 错误翻译：存储层错误 → HTTP 状态码 ----------

// writeStoreError 是「翻译层」。
// 存储层说的是「数据不存在 / 存储内部错误」，
// 客户端只看得懂 HTTP 状态码。翻译工作就放在接口层。
func (s *Server) writeStoreError(c *gin.Context, err error, id int) {
	switch {
	case errors.Is(err, model.ErrNotFound):
		writeError(c, http.StatusNotFound, notFoundMsg(id))
	case errors.Is(err, store.ErrInternal):
		// 内部细节只写进服务端日志，不发给客户端 ——
		// 把文件路径、SQL 语句暴露给外人是安全隐患。
		log.Printf("存储层错误: %v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
	default:
		log.Printf("未分类错误: %v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
	}
}

// ---------- 请求解析与响应写入的小工具 ----------

// memoID 从路径里取编号。
func memoID(c *gin.Context) (int, bool) {
	raw := c.Param("id")
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		writeError(c, http.StatusBadRequest, "id 必须是正整数，收到的是 "+strconv.Quote(raw))
		return 0, false
	}
	return id, true
}

func decodeInput(c *gin.Context) (model.MemoInput, bool) {
	var in model.MemoInput
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, http.StatusBadRequest, "请求体不是合法的 JSON："+err.Error())
		return model.MemoInput{}, false
	}
	if in.Title == "" {
		writeError(c, http.StatusBadRequest, "title 不能为空")
		return model.MemoInput{}, false
	}
	return in, true
}

// writeError 是「写一个错误 JSON」的唯一出口。
// Gin 的 c.JSON 会自己设 Content-Type 和状态码，所以原版那层 json.NewEncoder 的手工活被它接管了。
func writeError(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"error": msg})
}

func notFoundMsg(id int) string {
	return "没有编号为 " + strconv.Itoa(id) + " 的备忘录"
}

// 几个到处都要用的小工具：取路径参数、读请求体、写错误响应。
package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"todoapi/internal/model"
)

// parseID 从路径里取出编号。
// c.Param("id") 拿到的永远是字符串 —— URL 里没有类型，得自己转、自己校验。
func parseID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		writeError(c, http.StatusBadRequest, "id 必须是正整数")
		return 0, false
	}
	return id, true
}

// bindInput 读请求体、填结构体、校验标题。
// 失败时已经写好了响应，调用方直接 return 即可。
func bindInput(c *gin.Context, in *model.MemoInput) bool {
	if err := c.ShouldBindJSON(in); err != nil {
		writeError(c, http.StatusBadRequest, "请求体不是合法的 JSON")
		return false
	}

	// 服务端自己也校验一遍：谁都可以绕开前端直接调接口
	if strings.TrimSpace(in.Title) == "" {
		writeError(c, http.StatusBadRequest, "标题不能为空")
		return false
	}
	return true
}

// writeError 是「写一个错误 JSON」的唯一出口。
// 统一成 {"error": "..."}，前端那边就能用同一段代码解析。
func writeError(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"error": msg})
}

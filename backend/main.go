// 后端入口。三个接口：健康检查、读列表、新增一条。
// 数据暂时存在内存里（一个切片），进程一重启就回到初始状态。
package main

import (
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Memo 是一条待办。
//
// 结构体后面的反引号叫「标签（tag）」，是给编码器看的元信息：
// json:"id" 意思是「序列化成 JSON 时，这个字段叫 id」。
// 不写标签的话，输出的键会是大写的 ID / Title / Done —— 前端拿到会很别扭。
type Memo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// MemoInput 是客户端「提交上来」的东西。
//
// 故意和 Memo 分开：里面没有 ID 字段。
// 如果直接用 Memo 接收请求体，客户端就能自己指定 id，把别人的数据顶掉。
// 编号只能由服务端决定 —— 这条规矩在接数据库、接登录之后更重要。
type MemoInput struct {
	Title string `json:"title"`
}

// 内存里的「数据库」：一个切片 + 一个自增编号。
// 注意：这玩意儿在并发下不安全（两个请求同时 append 会打架），
// 单人演示够用，接数据库时这个问题自然消失。
var (
	memos = []Memo{
		{ID: 1, Title: "买牛奶", Done: false},
		{ID: 2, Title: "写周报", Done: true},
	}
	nextID = 3
)

func main() {
	// gin.Default() 已经自带了两个中间件：
	//   Logger   → 每来一个请求，终端打一行日志
	//   Recovery → 处理函数 panic 了，也不让整个进程挂掉，改成回 500
	r := gin.Default()

	// 注册路由：当有人用 GET 方法访问 /api/health，就执行后面这个函数。
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 读列表
	r.GET("/api/memos", func(c *gin.Context) {
		c.JSON(http.StatusOK, memos)
	})

	// 新增一条
	r.POST("/api/memos", func(c *gin.Context) {
		var in MemoInput

		// ShouldBindJSON 做两件事：读请求体、按 json 标签填充结构体。
		// 请求体不是合法 JSON 时返回错误 —— 这是客户端的问题，回 400。
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求体不是合法的 JSON"})
			return
		}

		// 服务端自己也校验一遍。前端的校验只是「少发一次注定失败的请求」，
		// 真正的守门人在这里 —— 因为谁都可以绕开前端直接调接口。
		if strings.TrimSpace(in.Title) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "标题不能为空"})
			return
		}

		memo := Memo{ID: nextID, Title: in.Title, Done: false}
		nextID++
		memos = append(memos, memo)

		// 201 Created：比 200 更准确 —— 不只是成功，还「创造了一个新资源」。
		c.JSON(http.StatusCreated, memo)
	})

	// 只监听本机回环地址，不对局域网开放。
	const addr = "127.0.0.1:8080"
	log.Println("后端已启动：http://" + addr)

	// Run 是阻塞的：这行不返回，程序就一直在这儿等请求。
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}

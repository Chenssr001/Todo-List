package api

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"memoapi/internal/model"
)

// Gin 的中间件长得和 net/http 版不一样：
//
//	func(c *gin.Context)
//
// 它不再「包住」next，而是排在一条处理链上，由 Gin 统一驱动。
// 中间件 return 之后，后面的处理函数照样会执行；「拦截」必须调用
// c.Abort()。c.Next() 的作用是「先让后面跑完，再回来执行剩下的代码」。

// Recovery 兜住处理函数里发生的 panic（程序崩溃），并回一个 JSON。
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("请求 %s %s 发生 panic: %v", c.Request.Method, c.Request.URL.Path, rec)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			}
		}()

		c.Next()
	}
}

// ---------- 登录守卫 ----------

// userKey 是往 gin.Context 里存用户时用的键。
//
// gin.Context 自带一个 Keys map（c.Set / c.Get），所以不需要再玩
// context.WithValue。代价是键是字符串，两个包都用 "user" 就会撞车，
// 所以这里定义成包级常量，只在 api 包内使用。
const userKey = "currentUser"

// RequireAuth 是「要求登录」的中间件。
//
// 它做三件事：
//  1. 从 Cookie 里取票
//  2. 拿票去 SessionStore 换人
//  3. 把人放进 gin.Context，然后放行
//
// 处理函数拿不到中间件的局部变量，但能从 c.Get(userKey) 取到用户。
func (s *Server) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(sessionCookieName)
		if err != nil {
			// 连 Cookie 都没有，不用查库了。
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
			return
		}

		user, err := s.sessions.SessionUser(token)
		if err != nil {
			if errors.Is(err, model.ErrSessionInvalid) {
				// 票不存在或过期。这不是服务器故障，是正常的「请重新登录」。
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "登录已过期，请重新登录"})
				return
			}
			log.Printf("读取会话失败: %v", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			return
		}

		c.Set(userKey, user)
		c.Next()
	}
}

// currentUser 从 gin.Context 里取当前用户。
//
// 第二个返回值是「有没有取到」。
// Go 里没有异常，所以「可能失败」的取值一律用 (值, ok) 两个返回值。
func currentUser(c *gin.Context) (model.PublicUser, bool) {
	v, ok := c.Get(userKey)
	if !ok {
		return model.PublicUser{}, false
	}
	// c.Get 返回的是 any，取出来还得断言成具体类型。
	u, ok := v.(model.PublicUser)
	return u, ok
}

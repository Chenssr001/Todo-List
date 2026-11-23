package api

import (
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"memoapi/internal/model"
	"memoapi/internal/store"
)

// ---------- 认证相关的四个处理函数 ----------

// handleRegister 注册：建账号 + 立刻登录。
//
// 流程：解析请求体 → 校验 → 算哈希 → 写 users 表 → 签票 → Set-Cookie。
func (s *Server) handleRegister(c *gin.Context) {
	var in model.RegisterInput
	// ShouldBindJSON 根据 Content-Type 选解码器，把 JSON 填进结构体。
	// 出错时它不写响应，把错误交给我们，这样错误文案才能自己定。
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, http.StatusBadRequest, "请求体不是合法的 JSON："+err.Error())
		return
	}

	// 统一转小写 + 去首尾空格，避免 Alice 和 alice 注册成两个账号。
	username := strings.ToLower(strings.TrimSpace(in.Username))
	if msg := validateCredentials(username, in.Password); msg != "" {
		writeError(c, http.StatusBadRequest, msg)
		return
	}

	// 关键一步：数据库里只存哈希，不存明文。
	// bcrypt 会自动加盐（salt），所以同样的密码每次算出来的哈希都不一样。
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("生成密码哈希失败: %v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	user, err := s.users.CreateUser(username, string(hash))
	if err != nil {
		switch {
		case errors.Is(err, model.ErrUserExists):
			writeError(c, http.StatusConflict, "用户名已存在")
		case errors.Is(err, store.ErrInternal):
			log.Printf("创建用户失败: %v", err)
			writeError(c, http.StatusInternalServerError, "服务器内部错误")
		default:
			log.Printf("创建用户失败: %v", err)
			writeError(c, http.StatusInternalServerError, "服务器内部错误")
		}
		return
	}

	if err := s.startSession(c, user.ID); err != nil {
		log.Printf("注册成功但创建会话失败: %v", err)
		// 用户已经建好了，只是自动登录没成功。让他手动登一次即可。
		writeError(c, http.StatusInternalServerError, "注册成功，但自动登录失败，请手动登录")
		return
	}

	// 201 Created：语义上比 200 更准确 —— 服务器新建了一个资源。
	c.JSON(http.StatusCreated, user.Public())
}

// handleLogin 登录：验密码 + 签票。
func (s *Server) handleLogin(c *gin.Context) {
	var in model.LoginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, http.StatusBadRequest, "请求体不是合法的 JSON："+err.Error())
		return
	}

	username := strings.ToLower(strings.TrimSpace(in.Username))
	if username == "" || in.Password == "" {
		writeError(c, http.StatusBadRequest, "用户名和密码不能为空")
		return
	}

	user, err := s.users.UserByName(username)
	if err != nil {
		if errors.Is(err, model.ErrUserNotFound) {
			// 用户不存在和密码错误，对外必须是同一句话。
			// 分开说，等于送对方一个「用户名枚举」接口。
			writeError(c, http.StatusUnauthorized, "用户名或密码错误")
			return
		}
		log.Printf("查询用户失败: %v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	// CompareHashAndPassword 会用哈希里记录的盐和成本参数重新算一遍。
	// 它内部用的是恒定时间比较，不会因为「前几位对上了」而变快。
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		writeError(c, http.StatusUnauthorized, "用户名或密码错误")
		return
	}

	if err := s.startSession(c, user.ID); err != nil {
		log.Printf("创建会话失败: %v", err)
		writeError(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}

	c.JSON(http.StatusOK, user.Public())
}

// handleLogout 退出：删票 + 清 Cookie。
func (s *Server) handleLogout(c *gin.Context) {
	if token, err := c.Cookie(sessionCookieName); err == nil {
		if err := s.sessions.DeleteSession(token); err != nil {
			// 删票失败不影响「清掉浏览器 Cookie」这个主要目的，记日志就行。
			log.Printf("删除会话失败: %v", err)
		}
	}

	s.clearSessionCookie(c)
	// 204 不能带响应体，所以这里只写状态码，不用 c.JSON。
	c.Status(http.StatusNoContent)
}

// handleMe 返回「当前登录的人是谁」。
//
// 前端刷新页面时先问它：200 就直接画待办，401 就画登录页。
// 它被 RequireAuth 挡着，所以进到这里时 Context 里一定有人。
func (s *Server) handleMe(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "请先登录")
		return
	}
	c.JSON(http.StatusOK, user)
}

// ---------- Cookie 与校验的小工具 ----------

// startSession 签一张票，并通过 Set-Cookie 发给浏览器。
func (s *Server) startSession(c *gin.Context, userID int) error {
	token, err := s.sessions.CreateSession(userID, sessionTTL)
	if err != nil {
		return err
	}

	// Gin 把 Cookie 的七个属性压成了位置参数，偏偏没有 SameSite。
	// 所以要先单独调 SetSameSite，再调 SetCookie —— 顺序不能反。
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(
		sessionCookieName,         // name
		token,                     // value
		int(sessionTTL.Seconds()), // maxAge（秒）
		"/",                       // path
		"",                        // domain：空 = 当前主机
		false,                     // secure：本地 http，不能设 true
		true,                      // httpOnly：JS 读不到
	)
	return nil
}

func (s *Server) clearSessionCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(
		sessionCookieName,
		"",
		-1, // 负数 = 立刻删除
		"/",
		"",
		false,
		true,
	)
}

// usernamePattern 只允许字母、数字、下划线，长度 3～20。
var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

// validateCredentials 返回空字符串表示通过，否则返回给用户看的错误信息。
func validateCredentials(username, password string) string {
	if !usernamePattern.MatchString(username) {
		return "用户名需为 3～20 位，只能包含字母、数字、下划线"
	}
	if utf8.RuneCountInString(password) < 8 {
		return "密码至少 8 位"
	}
	// bcrypt 只处理前 72 个字节，超了会直接报错。
	// 中文一个字 3 个字节，24 个汉字就到顶了。
	if len(password) > 72 {
		return "密码太长：bcrypt 最多处理 72 字节（约 24 个汉字）"
	}
	return ""
}

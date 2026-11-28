// Package model 只负责一件事：描述「数据长什么样」。
//
// 它不 import 任何项目内的包，也不做任何事 —— 没有函数、没有数据库、没有 HTTP。
// 这样 api 包和 store 包都能引用它，而它不依赖任何人。
package model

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
//
// Done 在这里出现，是因为 PUT 是「整体替换」：前端勾选时，
// 要把 title 和 done 一起送回来，服务端不留残余状态。
type MemoInput struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

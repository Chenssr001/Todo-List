// 待办的增删改查。四个函数都是「接收 db 和参数、返回数据或错误」，
// 不知道调用它们的是 HTTP 还是别的东西。
package store

import (
	"database/sql"

	"todoapi/internal/model"
)

// List 查出全部待办，按 id 从小到大。
func List(db *sql.DB) ([]model.Memo, error) {
	// Query 用于「可能有多行」的查询；QueryRow 用于「只想要一行」。
	rows, err := db.Query("SELECT id, title, done FROM memos ORDER BY id")
	if err != nil {
		return nil, err
	}
	// 游标用完必须关闭，否则连接不会还给连接池。defer 保证函数退出时一定执行。
	defer rows.Close()

	// 注意这里是「空切片」，不是 var out []model.Memo。
	// nil 切片序列化成 JSON 是 null，空切片才是 []。
	// 接口约定「永远返回数组」，没数据就是空数组 —— 前端拿到 null 会当场崩掉。
	out := []model.Memo{}

	// Next() 每调用一次，游标前移一行；返回 false 表示不能再前进了。
	for rows.Next() {
		var m model.Memo
		var done int // SQLite 没有布尔类型，done 是 0 / 1 的整数

		if err := rows.Scan(&m.ID, &m.Title, &done); err != nil {
			return nil, err
		}
		m.Done = done != 0
		out = append(out, m)
	}

	// 循环结束后必须再问一句 Err()。
	// 因为 Next() 返回 false 有两种可能：真的读完了，或者中途出错了。
	// 不查这一句，读一半出错的查询会被当成「查完了」，悄悄返回半份数据。
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

// Create 插入一条待办，返回带自增 id 的完整记录。
func Create(db *sql.DB, title string) (model.Memo, error) {
	// 那个 ? 是「占位符」。
	// 绝对不要写成 "VALUES ('" + title + "', 0)" 这种字符串拼接：
	// 用户只要输入  '); DROP TABLE memos; --  就能把你的表删掉。
	// 占位符让数据库把 title 当成「纯数据」，永远不会被当成 SQL 语句执行。
	res, err := db.Exec("INSERT INTO memos (title, done) VALUES (?, 0)", title)
	if err != nil {
		return model.Memo{}, err
	}

	// 插入之后，数据库知道新行的 id，但我们的结构体还不知道。
	// LastInsertId 就是去问这一句。
	id, err := res.LastInsertId()
	if err != nil {
		return model.Memo{}, err
	}

	return model.Memo{ID: int(id), Title: title, Done: false}, nil
}

// Update 改一条。第二个返回值表示「有没有找到这一条」。
//
// 返回值特意分成三个：结果、找到没有、错误。
// 这样接口层不用 import sql.ErrNoRows 也能区分「404」和「500」。
func Update(db *sql.DB, id int, in model.MemoInput) (model.Memo, bool, error) {
	// Go 的 bool 不能直接塞进 SQLite 的 INTEGER 列，显式转成 0 / 1 最稳
	done := 0
	if in.Done {
		done = 1
	}

	res, err := db.Exec(
		"UPDATE memos SET title = ?, done = ? WHERE id = ?",
		in.Title, done, id,
	)
	if err != nil {
		return model.Memo{}, false, err
	}

	// RowsAffected 告诉你「刚才这条语句改到了几行」。
	// 0 行 = 根本没有这个 id，接口层该回 404。
	n, err := res.RowsAffected()
	if err != nil {
		return model.Memo{}, false, err
	}
	if n == 0 {
		return model.Memo{}, false, nil
	}

	return model.Memo{ID: id, Title: in.Title, Done: in.Done}, true, nil
}

// Delete 删一条。第二个返回值表示「有没有删到东西」。
//
// 和 UPDATE 一样：删 0 行不报错，要自己看 RowsAffected。
func Delete(db *sql.DB, id int) (bool, error) {
	res, err := db.Exec("DELETE FROM memos WHERE id = ?", id)
	if err != nil {
		return false, err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}

	return n > 0, nil
}

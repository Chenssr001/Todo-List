package store

import (
	"database/sql"
	"errors"
	"fmt"

	"memoapi/internal/model"
)

// 本文件是备忘录的 SQLite 实现。

func (s *SQLiteStore) List(userID int) ([]model.Memo, error) {
	//执行数据库查询指令
	const q = `SELECT id, user_id, title, content, done
	           FROM memos WHERE user_id = ? ORDER BY id`
	rows, err := s.db.Query(q, userID)
	// 检查指令是否成功执行
	if err != nil {
		return nil, fmt.Errorf("%w: 查询列表失败: %v", ErrInternal, err)
	}
	defer rows.Close()
	//将查询到的信息写入内存
	list := make([]model.Memo, 0)
	for rows.Next() {
		m, err := scanMemo(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	//检查在写入内存的过程中途，是否突然断开了数据库连接
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: 遍历结果集失败: %v", ErrInternal, err)
	}
	return list, nil
}

// Get 按「编号 + 主人」查单条。
func (s *SQLiteStore) Get(userID, id int) (model.Memo, error) {
	//执行数据库语句查询
	const q = `SELECT id, user_id, title, content, done
	           FROM memos WHERE id = ? AND user_id = ?`
	//将信息写入内存
	m, err := scanMemo(s.db.QueryRow(q, id, userID))

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Memo{}, model.ErrNotFound
		}
		return model.Memo{}, err
	}
	return m, nil
}

// Create 插入一条备忘录，主人由参数决定（不能来自请求体）。
func (s *SQLiteStore) Create(userID int, in model.MemoInput) (model.Memo, error) {
	const q = `INSERT INTO memos (user_id, title, content, done) VALUES (?, ?, ?, ?)`

	res, err := s.db.Exec(q, userID, in.Title, in.Content, boolToInt(in.Done))
	if err != nil {
		return model.Memo{}, fmt.Errorf("%w: 插入失败: %v", ErrInternal, err)
	}

	newID, err := res.LastInsertId()
	if err != nil {
		return model.Memo{}, fmt.Errorf("%w: 获取新编号失败: %v", ErrInternal, err)
	}

	return model.Memo{
		ID:      int(newID),
		UserID:  userID,
		Title:   in.Title,
		Content: in.Content,
		Done:    in.Done,
	}, nil
}

// Update 整条更新，条件是「编号 + 主人」。
func (s *SQLiteStore) Update(userID, id int, in model.MemoInput) (model.Memo, error) {
	const q = `UPDATE memos SET title = ?, content = ?, done = ?
	           WHERE id = ? AND user_id = ?`

	res, err := s.db.Exec(q, in.Title, in.Content, boolToInt(in.Done), id, userID)
	if err != nil {
		return model.Memo{}, fmt.Errorf("%w: 更新失败: %v", ErrInternal, err)
	}
	//RowsAffected() 要报告的“错误”，指的是驱动无法查明执行影响了多少行，并非“数据库操作失败”。它阻止的是错误分类，并非崩溃.
	//如果只看affected，return一个modew.ErrNotFound，客户端看到“这条不存在”，而数据库里那条可能已经改好了。但是本项目中永远不会出现这种情况，因为我们只在单线程里操作数据库，且每条记录的主键是唯一的。
	affected, err := res.RowsAffected()
	if err != nil {
		return model.Memo{}, fmt.Errorf("%w: 获取影响行数失败: %v", ErrInternal, err)
	}
	if affected == 0 {
		return model.Memo{}, model.ErrNotFound
	}

	return model.Memo{ID: id, UserID: userID, Title: in.Title, Content: in.Content, Done: in.Done}, nil
}

// Delete 删除，同样只能删自己的。
func (s *SQLiteStore) Delete(userID, id int) (bool, error) {
	const q = `DELETE FROM memos WHERE id = ? AND user_id = ?`

	res, err := s.db.Exec(q, id, userID)
	if err != nil {
		return false, fmt.Errorf("%w: 删除失败: %v", ErrInternal, err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("%w: 获取影响行数失败: %v", ErrInternal, err)
	}
	return affected > 0, nil
}

// ---------- 辅助函数 ----------

// scannable 把 *sql.Row 和 *sql.Rows 的共同能力抽出来：两者类型不同，但都有 Scan 方法，所以可以用一个小接口统一处理。
type scannable interface {
	Scan(dest ...any) error
}

func scanMemo(row scannable) (model.Memo, error) {
	var (
		m    model.Memo
		done int // SQLite 没有布尔类型，先扫进 int 再转 bool
	)
	if err := row.Scan(&m.ID, &m.UserID, &m.Title, &m.Content, &done); err != nil {
		//for rows.Next() 永远不会产生它，这是为get() 准备的。get() 里如果查不到行，Scan 会返回 sql.ErrNoRows。
		if errors.Is(err, sql.ErrNoRows) {
			return model.Memo{}, err
		}
		return model.Memo{}, fmt.Errorf("%w: 读取记录失败: %v", ErrInternal, err)
	}
	m.Done = done != 0
	return m, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

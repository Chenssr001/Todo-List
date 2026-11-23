package store

import (
	"database/sql"
	"errors"
	"fmt"

	"memoapi/internal/model"
)

// 本文件是备忘录的 SQLite 实现。

func (s *SQLiteStore) List(userID int) ([]model.Memo, error) {
	const q = `SELECT id, user_id, title, content, done
	           FROM memos WHERE user_id = ? ORDER BY id`
	//执行数据库查询指令
	rows, err := s.db.Query(q, userID)
	//错误检查-检查查询指令是否成功执行
	if err != nil {
		return nil, fmt.Errorf("%w: 查询列表失败: %v", ErrInternal, err)
	}
	defer rows.Close()

	list := make([]model.Memo, 0)
	//将游标分别对应到每一行上
	for rows.Next() {
		//将查询到的一行进行数据类型转换，变为定义好的数据结构
		m, err := scanMemo(rows)
		//错误检查-在内存中的数据类型转换过程是否出错
		if err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	//错误检查-在写入内存的过程中途，是否突然断开了数据库连接或其它错误
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: 遍历结果集失败: %v", ErrInternal, err)
	}
	return list, nil
}

func (s *SQLiteStore) Get(userID, id int) (model.Memo, error) {
	const q = `SELECT id, user_id, title, content, done
	           FROM memos WHERE id = ? AND user_id = ?`
	//执行数据库语句查询
	row := s.db.QueryRow(q, id, userID)
	//这里不设置错误检查，因为QueryRow不是立即返回错误，返回一个 *sql.Row，错误处理依赖后文工具函数

	m, err := scanMemo(row)
	return m, err
}

func (s *SQLiteStore) Create(userID int, in model.MemoInput) (model.Memo, error) {
	const q = `INSERT INTO memos (user_id, title, content, done) VALUES (?, ?, ?, ?)`
	// 执行数据库语句
	res, err := s.db.Exec(q, userID, in.Title, in.Content, boolToInt(in.Done))
	//错误检查-检查查询指令是否成功执行
	if err != nil {
		return model.Memo{}, fmt.Errorf("%w: 插入失败: %v", ErrInternal, err)
	}

	//提取出查询出的新ID信息
	newID, err := res.LastInsertId()
	//错误检查-提取新ID时有无错误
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

func (s *SQLiteStore) Update(userID, id int, in model.MemoInput) (model.Memo, error) {
	const q = `UPDATE memos SET title = ?, content = ?, done = ?
	           WHERE id = ? AND user_id = ?`
	//执行数据库语句
	res, err := s.db.Exec(q, in.Title, in.Content, boolToInt(in.Done), id, userID)
	//错误检查-数据库语句是否成功执行
	if err != nil {
		return model.Memo{}, fmt.Errorf("%w: 更新失败: %v", ErrInternal, err)
	}
	

//由于此处使用Exec，所以语句执行成功不一定代表数据更新成功，需要做进一步检查
	//获取更新所受影响的行数
	affected, err := res.RowsAffected()
	//错误检查-获取所受影响的行数该过程是否出错
	if err != nil {
		return model.Memo{}, fmt.Errorf("%w: 获取影响行数失败: %v", ErrInternal, err)
	}
	//错误检查(对应前文数据库语句执行)-被影响的行数是否为0
	if affected == 0 {
		return model.Memo{}, model.ErrNotFound
	}

	return model.Memo{ID: id, UserID: userID, Title: in.Title, Content: in.Content, Done: in.Done}, nil
}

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

// ---------- 工具函数 ----------

// scannable 把 *sql.Row 和 *sql.Rows 的共同能力抽出来：两者类型不同，但都有 Scan 方法，所以可以用一个小接口统一处理。
type scannable interface {
	Scan(dest ...any) error
}

// 本工具函数专为list和get设计，执行数据类型的转换业务
// 注意这里直接返回能够被接口层直接识别的错误，所以调用方直接返回原生err
func scanMemo(row scannable) (model.Memo, error) {
	var (
		m    model.Memo
		done int // SQLite 没有布尔类型，先扫进 int 再转 bool
	)
	if err := row.Scan(&m.ID, &m.UserID, &m.Title, &m.Content, &done); err != nil {
		// rows.Next() 为 false 时压根不会调用 Scan，所以只有「查单条」才可能走到这里。
		// 这个工具函数具有专一性，所以为get遇到的额外功能做一个判断
		if errors.Is(err, sql.ErrNoRows) {
			return model.Memo{}, model.ErrNotFound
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

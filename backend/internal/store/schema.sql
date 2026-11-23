-- 建表脚本。程序每次启动都会执行一遍。
-- 因为全部是 IF NOT EXISTS，所以重复执行是安全的（幂等 idempotent）。

-- ------------------------------------------------------------------
-- 1. 用户表
-- ------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,

    -- COLLATE NOCASE：比较时不区分大小写。
    -- 数据库层面再上一道锁：Alice 和 alice 会被当成同一个用户名。
    -- UNIQUE：唯一约束，重名插入会直接失败（接口层翻译成 409）。
    username      TEXT    NOT NULL COLLATE NOCASE UNIQUE,

    -- 这里存的是 bcrypt 算出来的哈希，不是密码本身。
    -- 形如 $2a$10$....，长度固定 60 个字符左右。不用
    -- 不用BLOB，是出于可读性考虑，TEXT是编码后的字符串，BLOB是二进制数据。
    -- 不用CHAR(60)，是出于兼容性考虑，CHAR(60) 在 SQLite 里是固定长度，可能会有空格填充。
    -- 同时也没必要去定义长度，TEXT 类型在 SQLite 里是可变长度的。
    password_hash TEXT    NOT NULL,

    created_at    TEXT    NOT NULL DEFAULT (datetime('now'))
);

-- ------------------------------------------------------------------
-- 2. 会话表（登录票）
-- ------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS sessions (
    -- token 是服务端用 crypto/rand 生成的随机串，客户端看不到用户编号。
    token      TEXT    PRIMARY KEY,

    -- 外键：user_id 必须是 users 表里真实存在的 id。
    -- ON DELETE CASCADE：以后如果支持「注销账号」，这个用户的票会自动删掉。
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,

    -- 过期时间用 Unix 时间戳（秒）存，比较大小最方便。
    expires_at INTEGER NOT NULL
);

-- 按过期时间清理时要用到它。
CREATE INDEX IF NOT EXISTS idx_sessions_expires ON sessions (expires_at);

-- ------------------------------------------------------------------
-- 3. 备忘录表
-- ------------------------------------------------------------------
-- 和 version-4 相比只多了一列 user_id。
-- 注意：user_id 是 NOT NULL 且带外键，所以「没有主人的备忘录」根本插不进来。
CREATE TABLE IF NOT EXISTS memos (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title   TEXT    NOT NULL,
    content TEXT    NOT NULL DEFAULT '',
    done    INTEGER NOT NULL DEFAULT 0
);

-- 查询永远是 WHERE user_id = ?，所以索引以 user_id 打头。
CREATE INDEX IF NOT EXISTS idx_memos_user ON memos (user_id);

-- 「只看我的未完成」这种查询会同时用到两列，做一个联合索引。
CREATE INDEX IF NOT EXISTS idx_memos_user_done ON memos (user_id, done);

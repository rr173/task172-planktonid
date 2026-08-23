// Package store 提供基于 SQLite（modernc.org/sqlite，纯 Go 驱动）的持久化层。
// 所有实体表均以 TEXT/REAL/JSON 形式落盘，启动时执行幂等迁移；
// 关闭与重开数据库可完整恢复全部业务状态（重启恢复路径）。
package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// Store 封装 SQLite 连接与全部数据访问方法。
type Store struct {
	db *sql.DB
}

// Open 打开（或创建）SQLite 数据库并执行迁移。
// 路径 ":memory:" 用于测试；默认落盘路径支持重启恢复。
func Open(path string) (*Store, error) {
	dsn := path
	if path != ":memory:" {
		dsn = "file:" + path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1) // modernc sqlite 单写者；串行化避免锁竞争
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

// Close 关闭数据库连接。
func (s *Store) Close() error { return s.db.Close() }

// WithTx 在事务中执行 fn，自动提交或回滚。
// 业务包通过它保证多表写入的原子性（如争议生成 + 状态更新）。
func (s *Store) WithTx(fn func(tx *sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// DB 暴露底层句柄供审计/统计等只读查询使用。
func (s *Store) DB() *sql.DB { return s.db }

// now 返回统一的时间字符串（RFC3339 UTC）。
func now() string { return time.Now().UTC().Format(time.RFC3339) }

// marshal 将结构体序列化为 JSON 字符串，供 JSON 列落盘。
func marshal(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// unmarshal 将 JSON 字符串反序列化到目标结构体。
func unmarshal(s string, v any) error {
	if s == "" {
		return nil
	}
	return json.Unmarshal([]byte(s), v)
}

package config

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

const (
	// SQLite 数据库文件路径
	SQLiteDBPath = "./test.db"
)

// SQLiteConfig SQLite 配置结构
type SQLiteConfig struct {
	DBPath string
	DB     *sql.DB
}

// NewSQLiteClient 创建 SQLite 数据库连接
func NewSQLiteClient() (*SQLiteConfig, error) {
	db, err := sql.Open("sqlite3", SQLiteDBPath)
	if err != nil {
		return nil, err
	}

	// 测试连接
	if err := db.Ping(); err != nil {
		return nil, err
	}

	log.Printf("✅ Connected to SQLite database: %s\n", SQLiteDBPath)

	return &SQLiteConfig{
		DBPath: SQLiteDBPath,
		DB:     db,
	}, nil
}

// Close 关闭数据库连接
func (c *SQLiteConfig) Close() error {
	if c.DB != nil {
		return c.DB.Close()
	}
	return nil
}

// GetDB 获取数据库连接
func (c *SQLiteConfig) GetDB() *sql.DB {
	return c.DB
}

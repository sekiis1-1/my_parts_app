package database

import (
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// DB はアプリケーション全体で共有するデータベース接続保持用の変数
var DB *gorm.DB

// InitDB は指定されたパスのSQLiteデータベースに接続します
func InitDB(dbPath string) error {
	var err error

	// GORM v2 によるSQLite接続
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("DBオープンエラー: %w", err)
	}

	// 疎通確認のために基盤の *sql.DB を取得
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("sql.DB取得エラー: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("DB接続確認エラー: %w", err)
	}

	// WALモード有効化 (GORM Execの戻り値は *gorm.DB のため .Error で判定)
	if err := DB.Exec("PRAGMA journal_mode=WAL;").Error; err != nil {
		return fmt.Errorf("WALモード設定エラー: %w", err)
	}

	fmt.Println("SQLiteデータベースへの接続に成功しました")
	return nil
}

// CloseDB はデータベース接続を安全に閉じます
func CloseDB() {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err == nil {
			sqlDB.Close()
		}
	}
}

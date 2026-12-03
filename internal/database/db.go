package database

import (
	"fmt"
	"log"
	"my_parts_app/internal/logger"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// DB はアプリケーション全体で共有するデータベース接続保持用の変数
var DB *gorm.DB

// InitDB は指定されたパスのSQLiteデータベースに接続します
func InitDB(dbPath string) error {
	var err error

	// コンソールと database.log の両方へ Warn/Error を出力し、record not found は抑制
	gormLogger := gormlogger.New(
		log.New(logger.Writer(), "", log.LstdFlags),
		gormlogger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  gormlogger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	// GORM v2 によるSQLite接続
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: gormLogger,
	})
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

	// SQLite の接続プールを1本に固定し、WAL・外部キー設定を全クエリで一貫維持する
	sqlDB.SetMaxOpenConns(1)

	// WALモードおよび外部キー制約有効化
	if err := DB.Exec("PRAGMA journal_mode=WAL;").Error; err != nil {
		return fmt.Errorf("WALモード設定エラー: %w", err)
	}
	if err := DB.Exec("PRAGMA foreign_keys = ON;").Error; err != nil {
		return fmt.Errorf("外部キー設定エラー: %w", err)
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

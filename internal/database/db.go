package database

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // ドライバの初期化処理のみを実行するために _（ブランク識別子）でインポート
)

// DB はアプリケーション全体で共有するデータベース接続保持用の変数
var DB *sql.DB

// InitDB は指定されたパスのSQLiteデータベースに接続します
func InitDB(dbPath string) error {
	var err error
	// database/sql パッケージの Open 関数で接続を開く
	DB, err = sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("DBオープンエラー: %w", err)
	}

	// 実際にDBへ疎通確認（ピンポーンと鳴らすイメージ）
	if err := DB.Ping(); err != nil {
		return fmt.Errorf("DB接続確認エラー: %w", err)
	}

	// SQLiteのパフォーマンス向上のためのWALモード有効化
	_, err = DB.Exec("PRAGMA journal_mode=WAL;")
	if err != nil {
		return fmt.Errorf("WALモード設定エラー: %w", err)
	}

	fmt.Println("SQLiteデータベースへの接続に成功しました")
	return nil
}

// CloseDB はデータベース接続を安全に閉じます（★ 追加）
func CloseDB() {
	if DB != nil {
		DB.Close()
	}
}

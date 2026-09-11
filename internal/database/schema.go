package database

import (
	"fmt"
)

// InitSchema はアプリ起動時に必要なテーブルを作成します
func InitSchema() error {
	// ER図に基づく主要テーブルのDDL (CREATE TABLE)
	schema := `
	PRAGMA foreign_keys = ON;

	CREATE TABLE IF NOT EXISTS categories (
		category_id TEXT PRIMARY KEY,
		category_name TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS suppliers (
		supplier_id TEXT PRIMARY KEY,
		supplier_name TEXT NOT NULL,
		contact_person TEXT,
		phone TEXT,
		email TEXT,
		notes TEXT
	);

	CREATE TABLE IF NOT EXISTS warehouses (
		warehouse_id TEXT PRIMARY KEY,
		warehouse_name TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS employees (
		employee_id TEXT PRIMARY KEY,
		employee_name TEXT NOT NULL
	);
	`

	// DB.Exec は結果（行データ）を返さないSQL（CREATE TABLE, INSERT, UPDATEなど）を実行するメソッドです
	_, err := DB.Exec(schema)
	if err != nil {
		return fmt.Errorf("Phase 1 スキーマ作成失敗: %w", err)
	}

	// 初期データの投入（重複無視）
	seedQuery := `
	INSERT OR IGNORE INTO categories (category_id, category_name) VALUES ('CAT-01', '駆動・懸架系');
	INSERT OR IGNORE INTO suppliers (supplier_id, supplier_name, contact_person, phone, email, notes) VALUES ('SPR-002', '株式会社ジャスター機器', '渡邉信', '06-6451-6811', 'watanabe＠juster.co.jp', 'メイン取引先');
	INSERT OR IGNORE INTO warehouses (warehouse_id, warehouse_name) VALUES ('WH-001', '本社・本館・1F');
	INSERT OR IGNORE INTO employees (employee_id, employee_name) VALUES ('EMP-001', '寺井孝文');
	`
	_, _ = DB.Exec(seedQuery)
	if err != nil {
		return fmt.Errorf("テーブル初期化エラー: %w", err)
	}

	fmt.Println("データベーススキーマの初期化が完了しました")
	return nil
}

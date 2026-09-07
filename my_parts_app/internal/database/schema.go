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

	CREATE TABLE IF NOT EXISTS sub_categories (
		sub_category_id TEXT PRIMARY KEY,
		category_id TEXT NOT NULL,
		sub_category_name TEXT NOT NULL,
		FOREIGN KEY (category_id) REFERENCES categories(category_id)
	);

	CREATE TABLE IF NOT EXISTS small_categories (
		small_category_id TEXT PRIMARY KEY,
		sub_category_id TEXT NOT NULL,
		small_category_name TEXT NOT NULL,
		FOREIGN KEY (sub_category_id) REFERENCES sub_categories(sub_category_id)
	);

	CREATE TABLE IF NOT EXISTS items (
		item_id TEXT PRIMARY KEY,
		small_category_id TEXT NOT NULL,
		item_name TEXT NOT NULL,
		item_number TEXT,
		maker TEXT,
		unit TEXT NOT NULL,
		selling_price REAL DEFAULT 0,
		selling_price_updated_at DATETIME,
		notes TEXT,
		reorder_point INTEGER DEFAULT 0,
		is_asset_managed INTEGER DEFAULT 0,
		FOREIGN KEY (small_category_id) REFERENCES small_categories(small_category_id)
	);
	CREATE TABLE IF NOT EXISTS suppliers (
		supplier_id TEXT PRIMARY KEY,
		supplier_name TEXT NOT NULL,
		contact_person TEXT,
		phone TEXT
	);

	CREATE TABLE IF NOT EXISTS warehouses (
		warehouse_id TEXT PRIMARY KEY,
		warehouse_name TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS stock (
		item_id TEXT NOT NULL,
		warehouse_id TEXT NOT NULL,
		current_stock INTEGER DEFAULT 0,
		rack_location TEXT,
		PRIMARY KEY (item_id, warehouse_id),
		FOREIGN KEY (item_id) REFERENCES items(item_id),
		FOREIGN KEY (warehouse_id) REFERENCES warehouses(warehouse_id)
	);
	CREATE TABLE IF NOT EXISTS stock_transactions (
		transaction_id TEXT PRIMARY KEY,
		item_id TEXT NOT NULL,
		warehouse_id TEXT NOT NULL,
		transaction_type TEXT NOT NULL,
		quantity INTEGER NOT NULL,
		actual_unit_price REAL DEFAULT 0,
		transaction_date DATETIME NOT NULL,
		employee_id TEXT,
		FOREIGN KEY (item_id) REFERENCES items(item_id),
		FOREIGN KEY (warehouse_id) REFERENCES warehouses(warehouse_id)
	);
	`

	// DB.Exec は結果（行データ）を返さないSQL（CREATE TABLE, INSERT, UPDATEなど）を実行するメソッドです
	_, err := DB.Exec(schema)
	// テスト用初期カテゴリの投入
	seedQuery := `
	INSERT OR IGNORE INTO categories (category_id, category_name) VALUES ('CAT-01', '電子部品');
	INSERT OR IGNORE INTO sub_categories (sub_category_id, category_id, sub_category_name) VALUES ('SUB-01', 'CAT-01', 'リレー');
	INSERT OR IGNORE INTO small_categories (small_category_id, sub_category_id, small_category_name) VALUES ('SM-01', 'SUB-01', '小型リレー');
	INSERT OR IGNORE INTO warehouses (warehouse_id, warehouse_name) VALUES ('WH-00001', '本社メイン倉庫');
	`
	_, _ = DB.Exec(seedQuery)
	if err != nil {
		return fmt.Errorf("テーブル初期化エラー: %w", err)
	}

	fmt.Println("データベーススキーマの初期化が完了しました")
	return nil
}

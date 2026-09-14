package database

import (
	"fmt"
)

// アプリ起動時に必要なテーブル作成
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
		FOREIGN KEY (category_id) REFERENCES categories(category_id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS small_categories (
		small_category_id TEXT PRIMARY KEY,
		sub_category_id TEXT NOT NULL,
		small_category_name TEXT NOT NULL,
		sort_num INTEGER DEFAULT 0,
		notes TEXT,
		FOREIGN KEY (sub_category_id) REFERENCES sub_categories(sub_category_id) ON DELETE CASCADE
	);

	-- Phase 3 追加: 品目マスタテーブル
	CREATE TABLE IF NOT EXISTS items (
		item_id TEXT PRIMARY KEY,
		small_category_id TEXT NOT NULL,
		item_type TEXT,
		maker TEXT,
		item_name TEXT NOT NULL,
		item_number TEXT,
		notes TEXT,
		unit TEXT NOT NULL DEFAULT '個',
		selling_price REAL DEFAULT 0,
		selling_price_updated_at DATETIME,
		reorder_point INTEGER DEFAULT 0,
		is_asset_managed INTEGER DEFAULT 0,
		FOREIGN KEY (small_category_id) REFERENCES small_categories(small_category_id)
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
		return fmt.Errorf("Phase 3 スキーマ作成失敗: %w", err)
	}

	// 外部キーの階層順に沿って初期データを投入
	seedQuery := `
	INSERT OR IGNORE INTO categories (category_id, category_name) VALUES ('CAT-01', '駆動・懸架系');
	INSERT OR IGNORE INTO sub_categories (sub_category_id, category_id, sub_category_name) VALUES ('SUB-0101', 'CAT-01', '巻上・駆動装置');
	INSERT OR IGNORE INTO small_categories (small_category_id, sub_category_id, small_category_name, sort_num, notes) VALUES ('MOT', 'SUB-0101', 'モータ・駆動部', 10, '巻上用モータ、エンコーダ、冷却ファン');

	INSERT OR IGNORE INTO items (item_id, small_category_id, item_type, maker, item_name, item_number, notes, unit, selling_price, selling_price_updated_at, reorder_point, is_asset_managed)
	VALUES ('ITM-MOT-0001', 'MOT', 'PARTS', '三栄製作所', '巻上機 SKシリーズ SK50-2', 'SK50-2', '0.4kw 50Hz 20-25m/min ソラセ車:有', '機', 109400, '2026-07-01', 0, 0);

	INSERT OR IGNORE INTO suppliers (supplier_id, supplier_name, contact_person, phone, email, notes) VALUES ('SPR-002', '株式会社ジャスター機器', '渡邉信', '06-6451-6811', 'watanabe＠juster.co.jp', 'メイン取引先');
	INSERT OR IGNORE INTO warehouses (warehouse_id, warehouse_name) VALUES ('WH-001', '本社・本館・1F');
	INSERT OR IGNORE INTO employees (employee_id, employee_name) VALUES ('EMP-001', '寺井孝文');
	`

	// エラーチェックを追加し、初期データ投入失敗を検知できるように変更
	if _, err := DB.Exec(seedQuery); err != nil {
		return fmt.Errorf("Phase 3 初期データ投入失敗: %w", err)
	}

	fmt.Println("Phase 3: スキーマおよび初期データの登録が完了しました")
	return nil
}

package database

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// InitDB はデータベース接続を確立し、初期テーブル構造を生成します
func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("DB接続失敗: %w", err)
	}

	// WALモードと外部キー制約の有効化
	_, err = db.Exec(`
		PRAGMA journal_mode = WAL;
		PRAGMA foreign_keys = ON;
	`)
	if err != nil {
		return nil, fmt.Errorf("PRAGMA設定失敗: %w", err)
	}

	if err := createTables(db); err != nil {
		return nil, fmt.Errorf("テーブル初期化失敗: %w", err)
	}

	return db, nil
}

func createTables(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS employees (
		employee_id TEXT PRIMARY KEY,
		employee_name TEXT NOT NULL
	);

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
		unit TEXT NOT NULL DEFAULT '個',
		selling_price REAL NOT NULL DEFAULT 0,
		selling_price_updated_at DATETIME,
		notes TEXT,
		reorder_point INTEGER NOT NULL DEFAULT 0,
		is_asset_managed INTEGER NOT NULL DEFAULT 0,
		FOREIGN KEY (small_category_id) REFERENCES small_categories(small_category_id)
	);

	CREATE TABLE IF NOT EXISTS suppliers (
		supplier_id TEXT PRIMARY KEY,
		supplier_name TEXT NOT NULL,
		contact_person TEXT,
		phone TEXT
	);

	CREATE TABLE IF NOT EXISTS supplier_items (
		supplier_id TEXT NOT NULL,
		item_id TEXT NOT NULL,
		supplier_part_number TEXT,
		lead_time_days INTEGER DEFAULT 0,
		is_primary INTEGER DEFAULT 0,
		PRIMARY KEY (supplier_id, item_id),
		FOREIGN KEY (supplier_id) REFERENCES suppliers(supplier_id),
		FOREIGN KEY (item_id) REFERENCES items(item_id)
	);

	CREATE TABLE IF NOT EXISTS item_prices (
		price_id TEXT PRIMARY KEY,
		item_id TEXT NOT NULL,
		supplier_id TEXT NOT NULL,
		purchase_price REAL NOT NULL,
		start_date DATE NOT NULL,
		end_date DATE,
		revision_reason TEXT,
		FOREIGN KEY (item_id) REFERENCES items(item_id),
		FOREIGN KEY (supplier_id) REFERENCES suppliers(supplier_id)
	);

	CREATE TABLE IF NOT EXISTS warehouses (
		warehouse_id TEXT PRIMARY KEY,
		warehouse_name TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS stock (
		item_id TEXT NOT NULL,
		warehouse_id TEXT NOT NULL,
		current_stock INTEGER NOT NULL DEFAULT 0,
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
		transaction_date DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		employee_id TEXT,
		FOREIGN KEY (item_id) REFERENCES items(item_id),
		FOREIGN KEY (warehouse_id) REFERENCES warehouses(warehouse_id),
		FOREIGN KEY (employee_id) REFERENCES employees(employee_id)
	);

	CREATE TABLE IF NOT EXISTS managed_assets (
		asset_id TEXT PRIMARY KEY,
		item_id TEXT NOT NULL,
		serial_number TEXT,
		status TEXT NOT NULL DEFAULT '保管中',
		employee_id TEXT,
		FOREIGN KEY (item_id) REFERENCES items(item_id),
		FOREIGN KEY (employee_id) REFERENCES employees(employee_id)
	);
	`

	_, err := db.Exec(schema)
	return err
}

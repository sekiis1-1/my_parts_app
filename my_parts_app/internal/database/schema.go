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
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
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

	CREATE TABLE IF NOT EXISTS supplier_items (
		supplier_id TEXT NOT NULL,
		item_id TEXT NOT NULL,
		supplier_item_number TEXT,
		lead_time_days INTEGER DEFAULT 0,
		min_order_qty INTEGER DEFAULT 1,
		packing_unit_qty INTEGER DEFAULT 1,
		is_primary INTEGER DEFAULT 0,
		PRIMARY KEY (supplier_id, item_id),
		FOREIGN KEY (supplier_id) REFERENCES suppliers(supplier_id) ON DELETE CASCADE,
		FOREIGN KEY (item_id) REFERENCES items(item_id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS item_prices (
		price_id INTEGER PRIMARY KEY AUTOINCREMENT,
		item_id TEXT NOT NULL,
		supplier_id TEXT NOT NULL,
		purchase_price REAL DEFAULT 0,
		start_date DATETIME NOT NULL,
		revision_reason string,
		FOREIGN KEY (supplier_id) REFERENCES suppliers(supplier_id) ON DELETE CASCADE,
		FOREIGN KEY (item_id) REFERENCES items(item_id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS warehouses (
		warehouse_id TEXT PRIMARY KEY,
		warehouse_name TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS employees (
		employee_id TEXT PRIMARY KEY,
		employee_name TEXT NOT NULL
	);

	-- 拠点別現在庫・棚番テーブル
	CREATE TABLE IF NOT EXISTS stocks (
		item_id TEXT NOT NULL,
		warehouse_id TEXT NOT NULL,
		current_stock INTEGER NOT NULL DEFAULT 0,
		rack_location TEXT DEFAULT '',
		PRIMARY KEY (item_id, warehouse_id),
		FOREIGN KEY (item_id) REFERENCES items(item_id) ON DELETE CASCADE,
		FOREIGN KEY (warehouse_id) REFERENCES warehouses(warehouse_id) ON DELETE CASCADE
	);

	-- 入出庫・棚卸履歴テーブル
	CREATE TABLE IF NOT EXISTS stock_transactions (
		transaction_id INTEGER PRIMARY KEY AUTOINCREMENT,
		item_id TEXT NOT NULL,
		warehouse_id TEXT NOT NULL,
		transaction_type TEXT NOT NULL, -- "入庫", "出庫", "棚卸調整"
		quantity INTEGER NOT NULL,
		actual_unit_price REAL DEFAULT 0,
		transaction_date DATETIME DEFAULT CURRENT_TIMESTAMP,
		employee_id TEXT,
		FOREIGN KEY (item_id) REFERENCES items(item_id),
		FOREIGN KEY (warehouse_id) REFERENCES warehouses(warehouse_id),
		FOREIGN KEY (employee_id) REFERENCES employees(employee_id)
	);

	CREATE TABLE IF NOT EXISTS managed_assets (
		asset_id TEXT PRIMARY KEY,
		item_id TEXT NOT NULL,
		serial_number TEXT UNIQUE NOT NULL,
		status TEXT NOT NULL DEFAULT '保管中',
		employee_id TEXT DEFAULT null,
		FOREIGN KEY (item_id) REFERENCES items(item_id) ON DELETE CASCADE,
		FOREIGN KEY (employee_id) REFERENCES employees(employee_id) ON DELETE SET NULL
	);

	-- 発注ヘッダーテーブル (purchase_orders)
	CREATE TABLE IF NOT EXISTS purchase_orders (
		order_id INTEGER PRIMARY KEY AUTOINCREMENT,
		order_date TEXT NOT NULL,
		supplier_id TEXT NOT NULL,
		employee_id TEXT NOT NULL,
		site_name TEXT,
		assigned_employee_id TEXT,
		shipping_fee REAL NOT NULL DEFAULT 0.00,
		status TEXT NOT NULL DEFAULT 'ORDERED',
		notes TEXT,
		created_at TEXT NOT NULL DEFAULT (DATETIME('now', 'localtime')),
		updated_at TEXT NOT NULL DEFAULT (DATETIME('now', 'localtime')),
		FOREIGN KEY (supplier_id) REFERENCES suppliers(supplier_id),
		FOREIGN KEY (employee_id) REFERENCES employees(employee_id),
		FOREIGN KEY (assigned_employee_id) REFERENCES employees(employee_id)
	);

	-- 発注明細テーブル (purchase_order_items)
	CREATE TABLE IF NOT EXISTS purchase_order_items (
		order_item_id INTEGER PRIMARY KEY AUTOINCREMENT,
		order_id INTEGER NOT NULL,
		item_id TEXT NOT NULL,
		quantity INTEGER NOT NULL DEFAULT 1,
		unit_price REAL NOT NULL DEFAULT 0.00,
		shipping_fee REAL NOT NULL DEFAULT 0.00, -- ★明細ごとの送料を追加
		received_at TEXT,
		shipped_at TEXT,
		item_notes TEXT,
		created_at TEXT NOT NULL DEFAULT (DATETIME('now', 'localtime')),
		updated_at TEXT NOT NULL DEFAULT (DATETIME('now', 'localtime')),
		FOREIGN KEY (order_id) REFERENCES purchase_orders(order_id) ON DELETE CASCADE,
		FOREIGN KEY (item_id) REFERENCES items(item_id)
	);
	`

	if _, err := DB.Exec(schema); err != nil {
		return fmt.Errorf("Phase 5 スキーマ作成失敗: %w", err)
	}

	// 外部キーの階層順に沿って初期データを投入
	seedQuery := `
	INSERT OR IGNORE INTO categories
		(category_id, category_name)
	VALUES
		('CAT-01', '駆動・懸架系'),
		('CAT-02', '制御・電装系');
	INSERT OR IGNORE INTO sub_categories
		(sub_category_id, category_id, sub_category_name)
	VALUES
		('SUB-0101', 'CAT-01', '巻上・駆動装置'),
		('SUB-0201', 'CAT-02', '制御盤・電源');
	INSERT OR IGNORE INTO small_categories
		(small_category_id, sub_category_id, small_category_name, sort_num, notes)
	VALUES
		('MOT', 'SUB-0101', 'モータ・駆動部', 10, '巻上用モータ、エンコーダ、冷却ファン'),
		('RLY', 'SUB-0201', 'リレー・開閉器', 120, '電磁開閉器、リレー、コンタクタ、サーマル');

	INSERT OR IGNORE INTO items
		(item_id, small_category_id, item_type, maker, item_name, item_number, notes, unit, selling_price, selling_price_updated_at, reorder_point, is_asset_managed)
	VALUES
		('ITM-MOT-0001', 'MOT', 'PARTS', '三栄製作所', '巻上機 SKシリーズ SK50-2', 'SK50-2', '0.4kw 50Hz 20-25m/min ソラセ車:有', '機', 178000, '2026-07-01', 0, 0),
		('ITM-RLY-0001', 'RLY', 'PARTS', '富士電機', '新SCシリーズ 標準形補助継電器 SH-4', 'SH-4 ｺｲﾙAC100V 4A', '定格AC100V 4a接点', '個', 10740, '2026-05-13', 0, 0);

	INSERT OR IGNORE INTO suppliers
		(supplier_id, supplier_name, contact_person, phone, email, notes)
	VALUES
		('SUP-002', '株式会社ジャスター機器', '渡邉信', '06-6451-6811', 'watanabe＠juster.co.jp', 'メイン取引先'),
		('SUP-003', '株式会社三栄製作所', '', '0296-73-4888', '', 'メイン取引先');

	-- 取扱品目と単価履歴のシードデータ
	INSERT OR IGNORE INTO supplier_items
		(supplier_id, item_id, supplier_item_number, lead_time_days, min_order_qty, packing_unit_qty, is_primary)
	VALUES
		('SUP-003', 'ITM-MOT-0001', 'SK50-2', 0, 1, 1, 1),
		('SUP-002', 'ITM-RLY-0001', 'SH-4 ｺｲﾙAC100V 4A', 5, 1, 1, 1);

	INSERT OR IGNORE INTO item_prices
		(supplier_id, item_id, purchase_price, start_date, revision_reason)
	VALUES
		('SUP-003', 'ITM-MOT-0001', 109400, '2026-07-01', '初期登録'),
		('SUP-002', 'ITM-RLY-0001', 2260, '2026-05-13', '初期登録');

	INSERT OR IGNORE INTO warehouses
		(warehouse_id, warehouse_name)
	VALUES
		('WH-001', '本社・本館・1F');

	INSERT OR IGNORE INTO employees
		(employee_id, employee_name)
	VALUES
		('EMP-001', '寺井孝文');

	-- 初期在庫と入庫履歴
	INSERT OR IGNORE INTO stocks
		(item_id, warehouse_id, current_stock, rack_location)
	VALUES
		('ITM-RLY-0001', 'WH-001', 10, 'A-01-02');

	INSERT OR IGNORE INTO stock_transactions
		(item_id, warehouse_id, transaction_type, quantity, actual_unit_price, transaction_date, employee_id)
	VALUES
		('ITM-RLY-0001', 'WH-001', '入庫', 10, 2260, '2026-09-01 09:00:00', 'EMP-001');

	INSERT OR IGNORE INTO managed_assets
		(asset_id, item_id, serial_number, status, employee_id)
	VALUES
		('AST-0001', 'ITM-RLY-0001', 'SN-2026-001', '保管中', NULL);
	`

	// エラーチェックを追加し、初期データ投入失敗を検知できるように変更
	if _, err := DB.Exec(seedQuery); err != nil {
		return fmt.Errorf("Phase 5 初期データ投入失敗: %w", err)
	}

	fmt.Println("Phase 5: 在庫および入出庫履歴テーブルの作成が完了しました")
	return nil
}

# 社内パーツ管理システム データベース設計書

## 1. 基本仕様
* **対象DBMS** : SQLite (3.x)
* **文字コード** : UTF-8
* **外部キー制約** : 有効 (`PRAGMA foreign_keys = ON;` を使用)
* **物理名命名規則** : スネークケース（小文字＋アンダースコア）

---

## 2. テーブル一覧

| No | 物理テーブル名 | 論理テーブル名 | 概要 | 依存度 / 開発フェーズ |
|---|---|---|---|---|
| 1 | `categories` | 大分類マスタ | 品目の最上位カテゴリを管理 | Phase 1 (独立マスタ) |
| 2 | `sub_categories` | 中分類マスタ | 大分類に紐づく第2階層のカテゴリを管理 | Phase 2 (階層マスタ) |
| 3 | `small_categories` | 小分類マスタ | 中分類に紐づく第3階層のカテゴリ（採番ルール用）を管理 | Phase 2 (階層マスタ) |
| 4 | `makers` | メーカーマスタ | パーツ・資材の製造メーカー情報を管理 | Phase 1 (独立マスタ) |
| 5 | `items` | 品目マスタ | システムの中核となるパーツ・資材・品目情報を管理 | Phase 3 (中核マスタ) |
| 6 | `suppliers` | 仕入先マスタ | パーツの仕入先（メーカー・商事会社等）を管理 | Phase 1 (独立マスタ) |
| 7 | `supplier_items` | 仕入先取扱品目 | 仕入先ごとの取扱品番や発注単位などの設定を管理 | Phase 4 (取引・単価) |
| 8 | `item_prices` | 単価履歴 | 仕入先・品目ごとの仕入単価の改定履歴を管理 | Phase 4 (取引・単価) |
| 9 | `purchase_orders` | 発注ヘッダー | 仕入先単位の発注基本情報・合計金額・ステータスを管理 | Phase 5 (発注・入荷) |
| 10 | `purchase_order_sites` | 発注現場グループ | 発注に紐づく納入先現場および現場担当者を管理（三層構造の第2層） | Phase 5 (発注・入荷) |
| 11 | `purchase_order_items` | 発注明細 | 現場ごとの発注明細（数量・単価・送料・入荷状態）を管理（三層構造の第3層） | Phase 5 (発注・入荷) |
| 12 | `warehouses` | 倉庫・拠点マスタ | 保管エリア・倉庫情報を管理 | Phase 1 (独立マスタ) |
| 13 | `stocks` | 拠点別現在庫 | 倉庫ごとの品目の現在庫数および棚番を管理 | Phase 6 (在庫・入出庫) |
| 14 | `stock_transactions` | 入出庫履歴 | 入庫・出庫・棚卸調整の履歴を追跡・記録 | Phase 6 (在庫・入出庫) |
| 15 | `managed_assets` | 個体管理資産 | シリアルNoやIMEI等による個体識別および貸与状態を管理 | Phase 7 (資産管理) |
| 16 | `employees` | 従業員マスタ | 作業担当者・発注登録者および資産の使用者を管理 | Phase 1 (独立マスタ) |

---

## 3. テーブル詳細定義

### 3.1 `categories`（大分類マスタ）
* **概要** : 品目の最上位分類

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `category_id` | 大分類ID | TEXT | PRIMARY KEY | - | 例: `CAT-01` |
| `category_name` | 大分類名 | TEXT | NOT NULL | - | 例: 駆動・懸架系 |

---

### 3.2 `sub_categories`（中分類マスタ）
* **概要** : 大分類に紐づく中分類

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `sub_category_id` | 中分類ID | TEXT | PRIMARY KEY | - | 例: `SUB-0101` |
| `category_id` | 大分類ID | TEXT | FK, NOT NULL | - | `categories(category_id)` を参照 (ON DELETE CASCADE) |
| `sub_category_name` | 中分類名 | TEXT | NOT NULL | - | 例: サスペンション |

---

### 3.3 `small_categories`（小分類マスタ）
* **概要** : 中分類に紐づく小分類（品目ID自動採番の接頭辞等に使用）

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `small_category_id` | 小分類ID | TEXT | PRIMARY KEY | - | 例: `MOT`, `RLY` |
| `sub_category_id` | 中分類ID | TEXT | FK, NOT NULL | - | `sub_categories(sub_category_id)` を参照 (ON DELETE CASCADE) |
| `small_category_name` | 小分類名 | TEXT | NOT NULL | - | 例: リレー・開閉器 |
| `sort_num` | ソート番号 | INTEGER | - | `0` | 画面表示順 |
| `notes` | 補足 | TEXT | - | NULL | 補足説明 |

---

### 3.4 `makers`（メーカーマスタ）
* **概要** : パーツ・資材の製造メーカー管理用マスタ

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `maker_id` | メーカーID | TEXT / INTEGER | PRIMARY KEY | - | メーカー識別ID |
| `maker_name` | メーカー名 | TEXT | UNIQUE, NOT NULL | - | 例: 富士電機, オムロン |

---

### 3.5 `items`（品目マスタ）
* **概要** : パーツ・資材の中核マスタ

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `item_id` | 品目コード (SKU) | TEXT | PRIMARY KEY | - | 例: `ITM-RLY-00001` |
| `small_category_id` | 小分類ID | TEXT | FK, NOT NULL | - | `small_categories(small_category_id)` を参照 |
| `item_type` | 品目タイプ | TEXT | - | NULL | 例: `パーツ`, `サービス` |
| `maker` | メーカー | TEXT | - | NULL | 例: 富士電機 |
| `item_name` | 品名 | TEXT | NOT NULL | - | 品目名称 |
| `item_number` | 型式 / メーカー品番 | TEXT | - | NULL | 例: `SH-4` |
| `notes` | 補足 | TEXT | - | NULL | 補足情報 |
| `unit` | 数量単位 | TEXT | NOT NULL | `'個'` | 例: 個, ケース, 式, 缶, m |
| `selling_price` | 現在の売価 | REAL | - | `0` | 販売・提供価格 |
| `selling_price_updated_at` | 売価更新日時 | DATETIME | - | NULL | 売価最終更新日 |
| `reorder_point` | 発注点 | INTEGER | - | `0` | 在庫アラート基準数 |
| `is_asset_managed` | 個体管理フラグ | INTEGER | - | `0` | 0:対象外, 1:個体管理対象 |
| `updated_at` | 更新日時 | DATETIME | - | `CURRENT_TIMESTAMP` | レコード最終更新日時 |

---

### 3.6 `suppliers`（仕入先マスタ）
* **概要** : 部品・パーツの調達先情報

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `supplier_id` | 仕入先ID | TEXT | PRIMARY KEY | - | 例: `SUP-002` |
| `supplier_name` | 仕入先名 / 会社名 | TEXT | NOT NULL | - | 例: 株式会社ジャスター機器 |
| `contact_person` | 担当者名 | TEXT | - | NULL | 担当者氏名 |
| `phone` | 電話番号 | TEXT | - | NULL | 連絡先電話番号 |
| `email` | メールアドレス | TEXT | - | NULL | 連絡先メールアドレス |
| `notes` | 備考・メモ | TEXT | - | NULL | 備考 |

---

### 3.7 `supplier_items`（仕入先取扱品目）
* **概要** : 品目と仕入先の紐付けおよび取引条件

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `supplier_id` | 仕入先ID | TEXT | PK, FK | - | `suppliers(supplier_id)` を参照 (ON DELETE CASCADE) |
| `item_id` | 品目コード | TEXT | PK, FK | - | `items(item_id)` を参照 (ON DELETE CASCADE) |
| `supplier_item_number` | 仕入先品番 | TEXT | - | NULL | 仕入先側の管理用品番 |
| `lead_time_days` | 標準納入日数 | INTEGER | - | `0` | 納品リードタイム（日） |
| `min_order_qty` | 最小発注数量 | INTEGER | - | `1` | MOI |
| `packing_unit_qty` | 梱包単位数量 | INTEGER | - | `1` | 発注単位 |
| `is_primary` | メイン仕入先フラグ | INTEGER | - | `0` | 0:通常, 1:メイン仕入先 |
| `latest_purchase_price` | 最新仕入単価 | REAL | - | `0` | 直近の仕入参考単価 |

---

### 3.8 `item_prices`（仕入単価履歴）
* **概要** : 仕入単価の改定履歴（同一仕入先・同一品目・同一単価の場合は `start_date` を更新するUpsert制御）

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `price_id` | 単価履歴ID | INTEGER | PRIMARY KEY | AUTOINCREMENT | 連番ID |
| `item_id` | 品目コード | TEXT | FK, NOT NULL | - | `items(item_id)` を参照 (ON DELETE CASCADE) |
| `supplier_id` | 仕入先ID | TEXT | FK, NOT NULL | - | `suppliers(supplier_id)` を参照 (ON DELETE CASCADE) |
| `purchase_price` | 仕入単価 | REAL | - | `0` | 仕入価格 |
| `start_date` | 適用開始日 | DATETIME | NOT NULL | - | 価格適用開始日時 |
| `end_date` | 適用終了日 | DATETIME | - | NULL | 価格適用終了日時 |
| `revision_reason` | 改定理由 | TEXT | - | NULL | 原材料高騰等の理由 |

---

### 3.9 `purchase_orders`（発注ヘッダー）
* **概要** : 仕入先ごとの発注基本情報（三層構造の第1層）

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `order_id` | 発注ID | TEXT | PRIMARY KEY | - | 発注管理番号 |
| `order_date` | 発注日 | DATE / TEXT | NOT NULL | - | `YYYY-MM-DD` |
| `supplier_id` | 仕入先ID | TEXT | FK, NOT NULL | - | `suppliers(supplier_id)` を参照 |
| `employee_id` | 発注登録者ID | TEXT | FK, NOT NULL | - | `employees(employee_id)` を参照 |
| `status` | 発注ステータス | TEXT | NOT NULL | `'ORDERED'` | `ORDERED`（発注済）, `PARTIAL`（一部入荷）, `RECEIVED`（入荷完了） |
| `shipping_fee` | 送料合計 | REAL | - | `0` | 発注全体の送料合計額 |
| `notes` | 全体備考 | TEXT | - | NULL | 納入に関する伝達事項・申し送り |

---

### 3.10 `purchase_order_sites`（発注現場グループ）
* **概要** : 発注ヘッダー配下の納入先現場単位のグループ情報（三層構造の第2層）

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `site_id` | 発注現場ID | INTEGER / TEXT | PRIMARY KEY | - | 現場グループ識別ID |
| `order_id` | 発注ID | TEXT | FK, NOT NULL | - | `purchase_orders(order_id)` を参照 (ON DELETE CASCADE) |
| `site_name` | 現場名 | TEXT | - | NULL | 工事現場名（空欄時は在庫補充扱い） |
| `assigned_employee_id` | 現場担当者ID | TEXT | FK | NULL | `employees(employee_id)` を参照 |

---

### 3.11 `purchase_order_items`（発注明細）
* **概要** : 現場グループ配下の個別の資材発注明細および入荷状態（三層構造の第3層）

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `order_item_id` | 発注明細ID | INTEGER / TEXT | PRIMARY KEY | - | 明細識別ID |
| `site_id` | 発注現場ID | INTEGER / TEXT | FK, NOT NULL | - | `purchase_order_sites(site_id)` を参照 (ON DELETE CASCADE) |
| `item_id` | 品目コード | TEXT | FK, NOT NULL | - | `items(item_id)` を参照 |
| `quantity` | 発注数量 | INTEGER | NOT NULL | `1` | 発注数 |
| `unit_price` | 発注時単価 | REAL | - | `0` | 発注確定時の仕入単価 |
| `shipping_fee` | 明細送料 | REAL | - | `0` | 明細単位の送料 |
| `item_notes` | 明細備考 | TEXT | - | NULL | 品目ごとの備考 |
| `is_received` | 入荷済フラグ | INTEGER / BOOLEAN | - | `0` | 0:未入荷, 1:入荷確定済 |

---

### 3.12 `warehouses`（倉庫・拠点マスタ）
* **概要** : 実倉庫や社内保管エリア

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `warehouse_id` | 倉庫・拠点ID | TEXT | PRIMARY KEY | - | 例: `WH-001` |
| `warehouse_name` | 倉庫名 / 保管エリア | TEXT | NOT NULL | - | 例: 本社・本館・1F |

---

### 3.13 `stocks`（拠点別現在庫）
* **概要** : 拠点・倉庫ごとの品目のリアルタイム在庫数およびロケーション

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `item_id` | 品目コード | TEXT | PK, FK | - | `items(item_id)` を参照 (ON DELETE CASCADE) |
| `warehouse_id` | 倉庫ID | TEXT | PK, FK | - | `warehouses(warehouse_id)` を参照 (ON DELETE CASCADE) |
| `current_stock` | 現在庫数 | INTEGER | NOT NULL | `0` | 保管中の数量 |
| `rack_location` | 棚番 | TEXT | - | `''` | 例: `A-01-02` |

---

### 3.14 `stock_transactions`（入出庫・棚卸履歴）
* **概要** : 在庫の変動理由および履歴ログ

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `transaction_id` | 入出庫ID | INTEGER | PRIMARY KEY | AUTOINCREMENT | ログID |
| `item_id` | 品目コード | TEXT | FK, NOT NULL | - | `items(item_id)` を参照 |
| `warehouse_id` | 倉庫ID | TEXT | FK, NOT NULL | - | `warehouses(warehouse_id)` を参照 |
| `transaction_type` | 区分 | TEXT | NOT NULL | - | `入庫`, `出庫`, `棚卸調整` のいずれか |
| `quantity` | 数量 | INTEGER | NOT NULL | - | 変動数（増減） |
| `actual_unit_price` | 確定仕入単価 | REAL | - | `0` | 取引時点の実確定単価 |
| `transaction_date` | 処理日時 | DATETIME | - | `CURRENT_TIMESTAMP` | 処理が実行された日時 |
| `employee_id` | 作業担当者ID | TEXT | FK | NULL | `employees(employee_id)` を参照 |

---

### 3.15 `managed_assets`（個体管理資産）
* **概要** : 個体識別が必要な備品・社内資産の管理

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `asset_id` | 社内資産番号 | TEXT | PRIMARY KEY | - | 例: `AST-0001` |
| `item_id` | 品目コード | TEXT | FK, NOT NULL | - | `items(item_id)` を参照 (ON DELETE CASCADE) |
| `serial_number` | シリアルNo / IMEI | TEXT | UNIQUE, NOT NULL | - | 固有の識別番号 |
| `status` | 状態 | TEXT | NOT NULL | `'保管中'` | 例: 保管中, 貸与中, 廃棄 等 |
| `employee_id` | 使用者ID | TEXT | FK | NULL | `employees(employee_id)` を参照 (ON DELETE SET NULL) |

---

### 3.16 `employees`（従業員マスタ）
* **概要** : 社内ユーザー、発注登録者、現場担当者および資産の貸与先情報

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
|---|---|---|---|---|---|
| `employee_id` | 社員ID | TEXT | PRIMARY KEY | - | 例: `EMP-001` |
| `employee_name` | 氏名 | TEXT | NOT NULL | - | 社員氏名 |

---

## 4. 外部キー参照関係（リレーションシップ一覧）

* `sub_categories.category_id` -> `categories.category_id` (`ON DELETE CASCADE`)
* `small_categories.sub_category_id` -> `sub_categories.sub_category_id` (`ON DELETE CASCADE`)
* `items.small_category_id` -> `small_categories.small_category_id`
* `supplier_items.supplier_id` -> `suppliers.supplier_id` (`ON DELETE CASCADE`)
* `supplier_items.item_id` -> `items.item_id` (`ON DELETE CASCADE`)
* `item_prices.item_id` -> `items.item_id` (`ON DELETE CASCADE`)
* `item_prices.supplier_id` -> `suppliers.supplier_id` (`ON DELETE CASCADE`)
* `purchase_orders.supplier_id` -> `suppliers.supplier_id`
* `purchase_orders.employee_id` -> `employees.employee_id`
* `purchase_order_sites.order_id` -> `purchase_orders.order_id` (`ON DELETE CASCADE`)
* `purchase_order_sites.assigned_employee_id` -> `employees.employee_id`
* `purchase_order_items.site_id` -> `purchase_order_sites.site_id` (`ON DELETE CASCADE`)
* `purchase_order_items.item_id` -> `items.item_id`
* `stocks.item_id` -> `items.item_id` (`ON DELETE CASCADE`)
* `stocks.warehouse_id` -> `warehouses.warehouse_id` (`ON DELETE CASCADE`)
* `stock_transactions.item_id` -> `items.item_id`
* `stock_transactions.warehouse_id` -> `warehouses.warehouse_id`
* `stock_transactions.employee_id` -> `employees.employee_id`
* `managed_assets.item_id` -> `items.item_id` (`ON DELETE CASCADE`)
* `managed_assets.employee_id` -> `employees.employee_id` (`ON DELETE SET NULL`)

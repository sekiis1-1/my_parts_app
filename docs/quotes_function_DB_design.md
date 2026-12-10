
# 見積・現場・作業履歴 データベース設計案

## 1. 基本仕様・設計方針

* **対象DBMS / 文字コード / 外部キー**: SQLite (3.x) / UTF-8 / 外部キー有効（既存システムと統一）


* **宛先と現場の分離**: 見積書ヘッダで「宛先顧客（管理会社など）」と「対象現場・対象号機」を分けて保持し、管理会社宛て提出に対応
* **管理会社の変遷対応**: `sites` に現時点の管理会社（顧客マスタ参照）を持ちつつ、`site_management_histories` で変更履歴を追跡
* **作業・点検・交換の多号機対応**: 「作業ヘッダ（1件）」に対し「対象号機明細（1〜複数）」を紐づけ、号機ごとの個別記録と複数号機への一括適用の両方に対応
* **見積明細の2層構造**: 顧客向けに出す「表示名目（自動積算／手入力切替）」と、社内原価・発注連携用の「社内パーツリスト」を分離

---

## 2. ER図（概要）

```mermaid
erDiagram
    Customers ||--o{ Sites : "顧客・オーナー"
    Customers ||--o{ Sites : "現在の管理会社"
    Customers ||--o{ SiteManagementHistories : "管理会社履歴"
    Customers ||--o{ Quotes : "見積宛先"
    Sites ||--o{ SiteManagementHistories : "管理変遷"
    Sites ||--|{ EquipmentUnits : "設置号機"
    Sites ||--o{ Quotes : "対象現場"
    Sites ||--o{ WorkRecords : "対象現場"
    EquipmentUnits ||--o{ Quotes : "対象号機"
    EquipmentUnits ||--o{ WorkRecordUnits : "作業対象号機"
    WorkRecords ||--|{ WorkRecordUnits : "号機別明細"
    WorkRecordUnits ||--o{ WorkReplacedItems : "交換パーツ"
    Quotes ||--|{ QuoteDisplayItems : "表示名目"
    QuoteDisplayItems ||--o{ QuotePartAllocations : "社内パーツ"

    Customers {
        string customer_id PK "顧客ID"
        string customer_name "顧客名・会社名"
        string customer_kana "顧客名カナ"
        string phone "電話番号"
        string address "住所"
        string contact_person "担当者名"
        string source_system "取込元区分"
        string notes "備考"
        datetime updated_at "更新日時"
    }

    Sites {
        string site_id PK "現場ID"
        string site_name "現場名"
        string address "現場住所"
        string owner_customer_id FK "顧客・オーナーID"
        string current_management_customer_id FK "現在の管理会社ID"
        string notes "備考"
        datetime updated_at "更新日時"
    }

    SiteManagementHistories {
        int history_id PK "履歴ID"
        string site_id FK "現場ID"
        string customer_id FK "管理会社顧客ID"
        string start_date "担当開始日"
        string end_date "担当終了日"
        string notes "変更備考"
    }

    EquipmentUnits {
        string unit_id PK "号機管理ID"
        string site_id FK "所属現場ID"
        string unit_no "号機番号・名称"
        string equipment_type "設備種別"
        string model_spec "型式・仕様メモ"
        string notes "備考"
        datetime updated_at "更新日時"
    }

    WorkRecords {
        int work_id PK "作業ID"
        string site_id FK "対象現場ID"
        string work_type "作業区分"
        string work_date "実施日"
        string employee_id FK "担当従業員ID"
        string summary "作業概要・所見"
        string quote_id FK "関連見積ID"
    }

    WorkRecordUnits {
        int work_unit_id PK "作業号機明細ID"
        int work_id FK "作業ID"
        string unit_id FK "対象号機ID"
        string unit_notes "号機別作業メモ"
    }

    WorkReplacedItems {
        int replaced_id PK "交換明細ID"
        int work_unit_id FK "作業号機明細ID"
        string item_id FK "品目コード"
        real quantity "交換数量"
        string notes "備考"
    }

    Quotes {
        string quote_id PK "見積ID"
        string quote_no "見積書番号"
        string issue_date "発行日"
        string billing_customer_id FK "宛先顧客ID"
        string billing_customer_name "宛先表示名"
        string site_id FK "対象現場ID"
        string unit_id FK "対象号機ID"
        string subject "件名"
        string delivery_place "納入場所"
        string payment_terms "御支払条件"
        string valid_period "見積有効期間"
        string notes "備考・工期"
        string status "ステータス"
        datetime updated_at "更新日時"
    }

    QuoteDisplayItems {
        int display_item_id PK "表示行ID"
        string quote_id FK "見積ID"
        int sort_order "表示順"
        string category_label "項目"
        string display_name "摘要（表示名目）"
        real quantity "表示数量"
        string unit "表示単位"
        string calc_mode "金額計算モード"
        real unit_price "表示単価"
        real amount "表示金額"
    }

    QuotePartAllocations {
        int allocation_id PK "パーツ割当ID"
        int display_item_id FK "表示行ID"
        string item_id FK "品目コード"
        real part_quantity "使用数量"
        real unit_cost "仕入原価単価"
        string notes "社内メモ"
    }
```

---

## 3. テーブル一覧

| No | 物理テーブル名 | 論理テーブル名 | 概要 | 対象領域 |
| --- | --- | --- | --- | --- |
| 1 | `customers` | 顧客マスタ | 顧客大臣連携ベースの顧客・管理会社・取引先情報 | 顧客・現場 |
| 2 | `sites` | 現場マスタ | 「大阪工場」「和歌山倉庫」などの現場単位情報 | 顧客・現場 |
| 3 | `site_management_histories` | 現場管理会社履歴 | 管理会社が途中で変わった際の担当期間・変遷 | 顧客・現場 |
| 4 | `equipment_units` | 号機・設備マスタ | 現場に紐づく号機番号・設備種別・現行仕様 | 顧客・現場 |
| 5 | `work_records` | 作業・点検・交換ヘッダ | 1回の作業・点検・交換の共通情報・概要 | 作業履歴 |
| 6 | `work_record_units` | 作業対象号機明細 | 作業ごとの対象号機・号機別メモ | 作業履歴 |
| 7 | `work_replaced_items` | 交換パーツ明細 | 号機別作業で交換した品目・数量・備考 | 作業履歴 |
| 8 | `quotes` | 見積ヘッダ | 見積番号・宛先・現場・号機・条件・ステータス | 見積管理 |
| 9 | `quote_display_items` | 見積表示行（表示名目） | 見積書に表示される名目・数量・単位・計算モード・金額 | 見積管理 |
| 10 | `quote_part_allocations` | 見積社内パーツ明細 | 表示名目に紐づく社内使用パーツ・数量・原価情報 | 見積管理 |

---

## 4. テーブル詳細定義

### 4.1 顧客・現場・管理会社・号機

#### `customers`（顧客マスタ）

* **概要**: 顧客大臣から取り込む顧客・管理会社・取引先情報を管理

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
| --- | --- | --- | --- | --- | --- |
| `customer_id` | 顧客ID | `TEXT` | `PRIMARY KEY` | - | 顧客大臣コードまたは採番ID |
| `customer_name` | 顧客名・会社名 | `TEXT` | `NOT NULL` | - | 例: 株式会社アイワ、〇〇ビル管理株式会社 |
| `customer_kana` | 顧客名カナ | `TEXT` | - | `NULL` | 検索・ソート用 |
| `phone` | 電話番号 | `TEXT` | - | `NULL` | 代表電話番号 |
| `address` | 住所 | `TEXT` | - | `NULL` | 所在地 |
| `contact_person` | 担当者名 | `TEXT` | - | `NULL` | 窓口担当者 |
| `source_system` | 取込元区分 | `TEXT` | - | `'manual'` | 例: `'daidai'`（顧客大臣）、`'manual'`（手入力） |
| `notes` | 備考 | `TEXT` | - | `NULL` | メモ・特記事項 |
| `updated_at` | 更新日時 | `DATETIME` | - | `CURRENT_TIMESTAMP` | レコード更新日時 |

#### `sites`（現場マスタ）

* **概要**: 「大阪工場」「和歌山倉庫」などの現場単位の情報を管理

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
| --- | --- | --- | --- | --- | --- |
| `site_id` | 現場ID | `TEXT` | `PRIMARY KEY` | - | 現場識別ID（顧客大臣コード等） |
| `site_name` | 現場名 | `TEXT` | `NOT NULL` | - | 例: 大阪工場、和歌山倉庫 |
| `address` | 現場住所 | `TEXT` | - | `NULL` | 現場所在地・納入場所のベース情報 |
| `owner_customer_id` | 顧客・オーナーID | `TEXT` | `FK` | `NULL` | `customers(customer_id)` を参照 |
| `current_management_customer_id` | 現在の管理会社ID | `TEXT` | `FK` | `NULL` | `customers(customer_id)` を参照（現時点の管理会社） |
| `notes` | 備考 | `TEXT` | - | `NULL` | メモ・特記事項 |
| `updated_at` | 更新日時 | `DATETIME` | - | `CURRENT_TIMESTAMP` | レコード更新日時 |

#### `site_management_histories`（現場管理会社履歴）

* **概要**: 同一現場で管理会社が途中で変わった際の担当期間・変遷を記録

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
| --- | --- | --- | --- | --- | --- |
| `history_id` | 履歴ID | `INTEGER` | `PRIMARY KEY` | `AUTOINCREMENT` | 連番ID |
| `site_id` | 現場ID | `TEXT` | `FK, NOT NULL` | - | `sites(site_id)` を参照 (`ON DELETE CASCADE`) |
| `customer_id` | 管理会社顧客ID | `TEXT` | `FK, NOT NULL` | - | `customers(customer_id)` を参照 |
| `start_date` | 担当開始日 | `TEXT` | - | `NULL` | 例: `2025-04-01` |
| `end_date` | 担当終了日 | `TEXT` | - | `NULL` | 終了日（現在担当中の場合は `NULL`） |
| `notes` | 変更備考 | `TEXT` | - | `NULL` | 変更理由・引継ぎメモなど |

#### `equipment_units`（号機・設備マスタ）

* **概要**: 現場に紐づく「号機」および設備仕様を管理

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
| --- | --- | --- | --- | --- | --- |
| `unit_id` | 号機管理ID | `TEXT` | `PRIMARY KEY` | - | 号機識別ID |
| `site_id` | 所属現場ID | `TEXT` | `FK, NOT NULL` | - | `sites(site_id)` を参照 (`ON DELETE CASCADE`) |
| `unit_no` | 号機番号・名称 | `TEXT` | `NOT NULL` | - | 例: `1号機`、`E-2` |
| `equipment_type` | 設備種別 | `TEXT` | - | `NULL` | 例: ロープ式人荷用、油圧式荷物用など |
| `model_spec` | 型式・仕様メモ | `TEXT` | - | `NULL` | 現行機種・制御盤・インバータ・シーケンサ情報など |
| `notes` | 備考 | `TEXT` | - | `NULL` | メモ・特記事項 |
| `updated_at` | 更新日時 | `DATETIME` | - | `CURRENT_TIMESTAMP` | レコード更新日時 |

---

### 4.2 作業・点検・交換履歴

#### `work_records`（作業・点検・交換ヘッダ）

* **概要**: 1回の現場作業・点検・交換の共通情報を管理（単一号機・複数号機の両方に対応）

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
| --- | --- | --- | --- | --- | --- |
| `work_id` | 作業ID | `INTEGER` | `PRIMARY KEY` | `AUTOINCREMENT` | 連番ID |
| `site_id` | 対象現場ID | `TEXT` | `FK, NOT NULL` | - | `sites(site_id)` を参照 |
| `work_type` | 作業区分 | `TEXT` | `NOT NULL` | - | 例: `inspection`（点検）、`exchange`（交換）、`repair`（修理・工事） |
| `work_date` | 実施日 | `TEXT` | `NOT NULL` | - | 例: `2026-12-08` |
| `employee_id` | 担当従業員ID | `TEXT` | `FK` | `NULL` | `employees(employee_id)` を参照（既存マスタ連携）

 |
| `summary` | 作業概要・所見 | `TEXT` | - | `NULL` | 作業全体の概要・点検結果など |
| `quote_id` | 関連見積ID | `TEXT` | `FK` | `NULL` | `quotes(quote_id)` を参照（任意） |

#### `work_record_units`（作業対象号機明細）

* **概要**: 作業ヘッダに紐づく対象号機ごとの明細（号機ごとに異なる内容・重複作業の双方に対応）

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
| --- | --- | --- | --- | --- | --- |
| `work_unit_id` | 作業号機明細ID | `INTEGER` | `PRIMARY KEY` | `AUTOINCREMENT` | 連番ID |
| `work_id` | 作業ID | `INTEGER` | `FK, NOT NULL` | - | `work_records(work_id)` を参照 (`ON DELETE CASCADE`) |
| `unit_id` | 対象号機ID | `TEXT` | `FK, NOT NULL` | - | `equipment_units(unit_id)` を参照 |
| `unit_notes` | 号機別作業メモ | `TEXT` | - | `NULL` | その号機固有の作業内容・状態・次回対応など |

#### `work_replaced_items`（交換パーツ明細）

* **概要**: 号機ごとの作業で交換したパーツ（品目・数量・備考）を記録

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
| --- | --- | --- | --- | --- | --- |
| `replaced_id` | 交換明細ID | `INTEGER` | `PRIMARY KEY` | `AUTOINCREMENT` | 連番ID |
| `work_unit_id` | 作業号機明細ID | `INTEGER` | `FK, NOT NULL` | - | `work_record_units(work_unit_id)` を参照 (`ON DELETE CASCADE`) |
| `item_id` | 品目コード | `TEXT` | `FK` | `NULL` | `items(item_id)` を参照

 |
| `quantity` | 交換数量 | `REAL` | - | `1` | 交換した数量 |
| `notes` | 備考 | `TEXT` | - | `NULL` | 型式メモ・シリアル・取付位置など |

---

### 4.3 見積書作成・管理

#### `quotes`（見積ヘッダ）

* **概要**: 見積書全体の基本情報・宛先（管理会社等）・対象現場／号機・ステータスを管理

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
| --- | --- | --- | --- | --- | --- |
| `quote_id` | 見積ID | `TEXT` | `PRIMARY KEY` | - | 見積管理番号・採番ID |
| `quote_no` | 見積書番号 | `TEXT` | - | `NULL` | 帳票印字用の見積番号 |
| `issue_date` | 発行日 | `TEXT` | - | `NULL` | 例: `2026-12-08` |
| `billing_customer_id` | 宛先顧客ID | `TEXT` | `FK` | `NULL` | `customers(customer_id)` を参照（管理会社等） |
| `billing_customer_name` | 宛先表示名 | `TEXT` | `NOT NULL` | - | 見積書「〇〇御中」に出力する名称 |
| `site_id` | 対象現場ID | `TEXT` | `FK` | `NULL` | `sites(site_id)` を参照（任意） |
| `unit_id` | 対象号機ID | `TEXT` | `FK` | `NULL` | `equipment_units(unit_id)` を参照（任意） |
| `subject` | 件名 | `TEXT` | - | `NULL` | 工事名・案件名 |
| `delivery_place` | 納入場所 | `TEXT` | - | `NULL` | 例: 貴社屋内納 |
| `payment_terms` | 御支払条件 | `TEXT` | - | `NULL` | 例: 御相談の上 |
| `valid_period` | 見積有効期間 | `TEXT` | - | `'本見積書発行より３０日間とします'` | 見積書の有効期間文言 |
| `notes` | 備考・工期 | `TEXT` | - | `NULL` | 工期メモや補足事項 |
| `status` | ステータス | `TEXT` | `NOT NULL` | `'DRAFT'` | 例: `DRAFT`（作成中）、`SENT`（提出済）、`WON`（受注）、`LOST`（失注） |
| `updated_at` | 更新日時 | `DATETIME` | - | `CURRENT_TIMESTAMP` | レコード更新日時 |

#### `quote_display_items`（見積表示行・表示名目）

* **概要**: 見積書上に実際に表示・印字される名目行（自動計算／任意手入力を切替可能）

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
| --- | --- | --- | --- | --- | --- |
| `display_item_id` | 表示行ID | `INTEGER` | `PRIMARY KEY` | `AUTOINCREMENT` | 連番ID |
| `quote_id` | 見積ID | `TEXT` | `FK, NOT NULL` | - | `quotes(quote_id)` を参照 (`ON DELETE CASCADE`) |
| `sort_order` | 表示順 | `INTEGER` | `NOT NULL` | `0` | 見積明細の並び順 |
| `category_label` | 項目 | `TEXT` | - | `NULL` | 帳票「項目」欄用 |
| `display_name` | 摘要（表示名目） | `TEXT` | `NOT NULL` | - | 例: `インバータ一式` |
| `quantity` | 表示数量 | `REAL` | `NOT NULL` | `1` | 見積書に表示する数量 |
| `unit` | 表示単位 | `TEXT` | - | `'式'` | 例: `式`、`個`、`台` |
| `calc_mode` | 金額計算モード | `TEXT` | `NOT NULL` | `'auto'` | `'auto'`（紐づきパーツ合計自動反映）、`'manual'`（任意手入力） |
| `unit_price` | 表示単価 | `REAL` | `NOT NULL` | `0` | 見積書に表示・計算する単価 |
| `amount` | 表示金額 | `REAL` | `NOT NULL` | `0` | 見積書に表示・合計集計する金額（税抜） |

#### `quote_part_allocations`（見積社内パーツ明細）

* **概要**: 表示名目に紐づく社内管理用の実パーツリスト（顧客提出用Excelには非表示・原価／発注連携用）

| カラム物理名 | 論理名 | データ型 | 制約 | 初期値 | 説明・備考 |
| --- | --- | --- | --- | --- | --- |
| `allocation_id` | パーツ割当ID | `INTEGER` | `PRIMARY KEY` | `AUTOINCREMENT` | 連番ID |
| `display_item_id` | 表示行ID | `INTEGER` | `FK, NOT NULL` | - | `quote_display_items(display_item_id)` を参照 (`ON DELETE CASCADE`) |
| `item_id` | 品目コード | `TEXT` | `FK` | `NULL` | `items(item_id)` を参照（既存品目マスタ連携）

 |
| `part_quantity` | 使用数量 | `REAL` | `NOT NULL` | `1` | その名目内で使用するパーツ数 |
| `unit_cost` | 仕入原価単価 | `REAL` | `NOT NULL` | `0` | 社内原価算出用の単価（`item_prices` 等から引用・調整）

 |
| `notes` | 社内メモ | `TEXT` | - | `NULL` | 選定理由・型式メモなど |

---

## 5. 外部キー参照関係（リレーションシップ一覧）

* `sites.owner_customer_id` -> `customers.customer_id`
* `sites.current_management_customer_id` -> `customers.customer_id`
* `site_management_histories.site_id` -> `sites.site_id` (`ON DELETE CASCADE`)
* `site_management_histories.customer_id` -> `customers.customer_id`
* `equipment_units.site_id` -> `sites.site_id` (`ON DELETE CASCADE`)
* `work_records.site_id` -> `sites.site_id`
* `work_records.employee_id` -> `employees.employee_id`


* `work_records.quote_id` -> `quotes.quote_id`
* `work_record_units.work_id` -> `work_records.work_id` (`ON DELETE CASCADE`)
* `work_record_units.unit_id` -> `equipment_units.unit_id`
* `work_replaced_items.work_unit_id` -> `work_record_units.work_unit_id` (`ON DELETE CASCADE`)
* `work_replaced_items.item_id` -> `items.item_id`


* `quotes.billing_customer_id` -> `customers.customer_id`
* `quotes.site_id` -> `sites.site_id`
* `quotes.unit_id` -> `equipment_units.unit_id`
* `quote_display_items.quote_id` -> `quotes.quote_id` (`ON DELETE CASCADE`)
* `quote_part_allocations.display_item_id` -> `quote_display_items.display_item_id` (`ON DELETE CASCADE`)
* `quote_part_allocations.item_id` -> `items.item_id`

---

## 6. 既存DBとの相関を含めたER図

```mermaid
erDiagram
    Categories ||--|{ SubCategories : "所有"
    SubCategories ||--|{ SmallCategories : "所有"
    SmallCategories ||--|{ Items : "分類"
    Makers ||--o{ Items : "製造"

    Suppliers ||--|{ SupplierItems : "取扱設定"
    Items ||--|{ SupplierItems : "仕入先紐付"

    Items ||--o{ ItemPrices : "価格改定履歴"
    Suppliers ||--o{ ItemPrices : "単価提供"

    Suppliers ||--o{ PurchaseOrders : "発注先"
    Employees ||--o{ PurchaseOrders : "発注登録"
    PurchaseOrders ||--|{ PurchaseOrderSites : "現場グループ"
    Employees ||--o{ PurchaseOrderSites : "現場担当"
    PurchaseOrderSites ||--|{ PurchaseOrderItems : "発注明細"
    Items ||--o{ PurchaseOrderItems : "発注品目"

    Items ||--o{ Stocks : "保管"
    Warehouses ||--|{ Stocks : "配置"

    Items ||--o{ StockTransactions : "変動記録"
    Warehouses ||--o{ StockTransactions : "入出庫拠点"
    Employees ||--o{ StockTransactions : "作業担当"

    Items ||--o{ ManagedAssets : "個体識別"
    Employees ||--o{ ManagedAssets : "貸与"

    Customers ||--o{ Sites : "顧客・オーナー"
    Customers ||--o{ Sites : "現在の管理会社"
    Customers ||--o{ SiteManagementHistories : "管理会社履歴"
    Customers ||--o{ Quotes : "見積宛先"
    Sites ||--o{ SiteManagementHistories : "管理変遷"
    Sites ||--|{ EquipmentUnits : "設置号機"
    Sites ||--o{ Quotes : "対象現場"
    Sites ||--o{ WorkRecords : "対象現場"
    EquipmentUnits ||--o{ Quotes : "対象号機"
    EquipmentUnits ||--o{ WorkRecordUnits : "作業対象号機"
    WorkRecords ||--|{ WorkRecordUnits : "号機別明細"
    WorkRecordUnits ||--o{ WorkReplacedItems : "交換パーツ"
    Quotes ||--|{ QuoteDisplayItems : "表示名目"
    QuoteDisplayItems ||--o{ QuotePartAllocations : "社内パーツ"
    Quotes ||--o{ WorkRecords : "関連見積"

    Items ||--o{ WorkReplacedItems : "交換品目"
    Items ||--o{ QuotePartAllocations : "見積パーツ"
    Employees ||--o{ WorkRecords : "担当従業員"

    Categories {
        string category_id PK "大分類ID (品目)"
        string category_name "大分類名"
    }

    SubCategories {
        string sub_category_id PK "中分類ID"
        string category_id FK "大分類ID"
        string sub_category_name "中分類名"
    }

    SmallCategories {
        string small_category_id PK "小分類ID (品種)"
        string sub_category_id FK "中分類ID"
        string small_category_name "小分類名"
        int sort_num "ソート番号"
        string notes "補足"
    }

    Makers {
        string maker_id PK "メーカーID"
        string maker_name "メーカー名"
    }

    Items {
        string item_id PK "品目コード / SKU (ID)"
        string small_category_id FK "小分類ID"
        string item_type "品目タイプ"
        string maker "メーカー"
        string item_name "品名"
        string item_number "型式 / メーカー品番"
        string notes "補足"
        string unit "数量単位 (個, 缶, m等)"
        decimal selling_price "現在の売価"
        datetime selling_price_updated_at "売価更新日"
        int reorder_point "発注点"
        boolean is_asset_managed "個体管理フラグ"
        datetime updated_at "更新日時"
    }

    Suppliers {
        string supplier_id PK "仕入先ID (仕入れ元)"
        string supplier_name "仕入先名 / 会社名"
        string contact_person "担当者名"
        string phone "電話番号"
        string email "メールアドレス"
        string notes "備考・メモ"
    }

    SupplierItems {
        string supplier_id PK, FK "仕入先ID"
        string item_id PK, FK "品目コード"
        string supplier_item_number "仕入先品番"
        int lead_time_days "標準納入日数"
        int min_order_qty "最小発注数量"
        int packing_unit_qty "梱包単位数量"
        boolean is_primary "メイン仕入先フラグ"
        decimal latest_purchase_price "最新仕入単価"
    }

    ItemPrices {
        string price_id PK "単価履歴ID"
        string item_id FK "品目コード"
        string supplier_id FK "仕入先ID"
        decimal purchase_price "仕入単価 (仕入値)"
        date start_date "適用開始日"
        date end_date "適用終了日"
        string revision_reason "改定理由 (原材料高騰等)"
    }

    PurchaseOrders {
        string order_id PK "発注ID"
        date order_date "発注日"
        string supplier_id FK "仕入先ID"
        string employee_id FK "発注登録者ID"
        string status "ステータス (ORDERED/PARTIAL/RECEIVED)"
        decimal shipping_fee "送料合計"
        string notes "全体備考"
    }

    PurchaseOrderSites {
        string site_id PK "発注現場ID"
        string order_id FK "発注ID"
        string site_name "現場名"
        string assigned_employee_id FK "現場担当者ID"
    }

    PurchaseOrderItems {
        string order_item_id PK "発注明細ID"
        string site_id FK "発注現場ID"
        string item_id FK "品目コード"
        int quantity "発注数量"
        decimal unit_price "発注時単価"
        decimal shipping_fee "明細送料"
        string item_notes "明細備考"
        boolean is_received "入荷済フラグ"
    }

    Warehouses {
        string warehouse_id PK "倉庫・拠点ID"
        string warehouse_name "倉庫名 / 保管エリア"
    }

    Stocks {
        string item_id PK, FK "品目コード"
        string warehouse_id PK, FK "倉庫ID"
        int current_stock "現在庫数"
        string rack_location "棚番 (例: A-01-02)"
    }

    StockTransactions {
        string transaction_id PK "入出庫ID"
        string item_id FK "品目コード"
        string warehouse_id FK "倉庫ID"
        string transaction_type "区分 (入庫/出庫/棚卸調整)"
        int quantity "数量 (+ / -)"
        decimal actual_unit_price "実際の購入・仕入確定単価"
        datetime transaction_date "処理日時"
        string employee_id FK "作業担当者ID"
    }

    ManagedAssets {
        string asset_id PK "社内資産番号"
        string item_id FK "品目コード"
        string serial_number "シリアルNo / IMEI"
        string status "状態 (保管中/貸与中等)"
        string employee_id FK "使用者ID"
    }

    Employees {
        string employee_id PK "社員ID"
        string employee_name "氏名"
    }

    Customers {
        string customer_id PK "顧客ID"
        string customer_name "顧客名・会社名"
        string customer_kana "顧客名カナ"
        string phone "電話番号"
        string address "住所"
        string contact_person "担当者名"
        string source_system "取込元区分"
        string notes "備考"
        datetime updated_at "更新日時"
    }

    Sites {
        string site_id PK "現場ID"
        string site_name "現場名"
        string address "現場住所"
        string owner_customer_id FK "顧客・オーナーID"
        string current_management_customer_id FK "現在の管理会社ID"
        string notes "備考"
        datetime updated_at "更新日時"
    }

    SiteManagementHistories {
        int history_id PK "履歴ID"
        string site_id FK "現場ID"
        string customer_id FK "管理会社顧客ID"
        string start_date "担当開始日"
        string end_date "担当終了日"
        string notes "変更備考"
    }

    EquipmentUnits {
        string unit_id PK "号機管理ID"
        string site_id FK "所属現場ID"
        string unit_no "号機番号・名称"
        string equipment_type "設備種別"
        string model_spec "型式・仕様メモ"
        string notes "備考"
        datetime updated_at "更新日時"
    }

    WorkRecords {
        int work_id PK "作業ID"
        string site_id FK "対象現場ID"
        string work_type "作業区分"
        string work_date "実施日"
        string employee_id FK "担当従業員ID"
        string summary "作業概要・所見"
        string quote_id FK "関連見積ID"
    }

    WorkRecordUnits {
        int work_unit_id PK "作業号機明細ID"
        int work_id FK "作業ID"
        string unit_id FK "対象号機ID"
        string unit_notes "号機別作業メモ"
    }

    WorkReplacedItems {
        int replaced_id PK "交換明細ID"
        int work_unit_id FK "作業号機明細ID"
        string item_id FK "品目コード"
        real quantity "交換数量"
        string notes "備考"
    }

    Quotes {
        string quote_id PK "見積ID"
        string quote_no "見積書番号"
        string issue_date "発行日"
        string billing_customer_id FK "宛先顧客ID"
        string billing_customer_name "宛先表示名"
        string site_id FK "対象現場ID"
        string unit_id FK "対象号機ID"
        string subject "件名"
        string delivery_place "納入場所"
        string payment_terms "御支払条件"
        string valid_period "見積有効期間"
        string notes "備考・工期"
        string status "ステータス"
        datetime updated_at "更新日時"
    }

    QuoteDisplayItems {
        int display_item_id PK "表示行ID"
        string quote_id FK "見積ID"
        int sort_order "表示順"
        string category_label "項目"
        string display_name "摘要（表示名目）"
        real quantity "表示数量"
        string unit "表示単位"
        string calc_mode "金額計算モード"
        real unit_price "表示単価"
        real amount "表示金額"
    }

    QuotePartAllocations {
        int allocation_id PK "パーツ割当ID"
        int display_item_id FK "表示行ID"
        string item_id FK "品目コード"
        real part_quantity "使用数量"
        real unit_cost "仕入原価単価"
        string notes "社内メモ"
    }
```

---

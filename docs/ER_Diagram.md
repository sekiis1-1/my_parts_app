### `ER_Diagram.md`（更新版）
~~~mermaid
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
~~~

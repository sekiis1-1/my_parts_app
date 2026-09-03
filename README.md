# Ordering-and-Inventory-Management-System
発注および、在庫、売価等の管理用システムです。

社内パーツ管理システム 要件定義
1. システム概要
システム名称: 社内パーツ管理システム（仮）

目的: 社内（約50人規模）におけるパーツ・備品・社内資産の在庫、入出庫、価格履歴、個体識別を一元管理し、管理者権限不要で容易に配布・保守・運用が可能な環境を提供する。

運用形態: 社内サーバー（または代表PC 1台）上で単一実行ファイル（.exe）を常駐起動し、各社内端末のWebブラウザからHTTPアクセスして利用する。

2. システム構成・技術スタック
バックエンド: Go (net/http または Gin)

フロントエンド: Vue 3 (Vite + TypeScript/JavaScript) - SPA構成

データベース: SQLite (modernc.org/sqlite - Cgo不要の純粋Go製ドライバ)

パッケージング: go:embed（Vue 3のビルド成果物をGoバイナリに内蔵し、単一 .exe ファイル化）

動作環境: Windows 10 / 11（管理者権限不要）

3. 機能要件
3.1 マスタ管理モジュール
カテゴリ管理: 大分類・中分類・小分類の3階層による分類構造を管理する。

品目（Item）管理:

品目基本情報（品名、型式/メーカー品番、メーカー、単位、発注点、個体管理フラグ、補足）の登録・編集。

小分類IDと既存件数に基づく自動採番ロジック（例: ITM-RLY-00001）による品目コード発行。

仕入先（Supplier）管理: 仕入先情報（社名、担当者、電話番号）および品目ごとの取扱設定（仕入先側品番、標準納入日数、メイン仕入先フラグ）の管理。

3.2 単価・価格履歴管理モジュール
売価管理: 品目の現在売価および更新日時の管理。

仕入単価改定履歴: 仕入先ごとの仕入単価、適用開始日・終了日、改定理由（原材料高騰等）の履歴保持。

3.3 在庫・入出庫管理モジュール
拠点・倉庫管理: 倉庫・保管エリアマスタの管理。

在庫数・棚番管理: 拠点ごとの品目現在庫数および棚番（例: A-01-02）の保持。

入出庫履歴（StockTransactions）: 入庫、出庫、棚卸調整の区分に応じた数量変動記録、確定仕入単価、処理日時、作業担当者の記録。

3.4 社内資産・個体管理モジュール
個体識別（ManagedAssets）: 個体管理フラグが有効な品目に対し、シリアルNo/IMEI等による社内資産番号の発行およびステータス管理（保管中/貸与中等）。

貸与管理: 従業員マスタ（Employees）と紐付けた資産の貸与先管理。

4. 非機能要件
4.1 ポータビリティ・配布性
単一バイナリ配布: Webサーバー、フロントエンド資産、ビジネスロジックを1つの .exe ファイルに統合。

環境独立性: 実行対象PCにGo、Node.js、Webサーバー（Apache/Nginx等）の事前インストールを不要とする。

4.2 バックアップおよび保守性
定期自動バックアップ: config.json の設定（例: 24時間間隔）に基づき、Goのバックグラウンド処理（ゴルーチン）から VACUUM INTO SQLを発行し、一貫性を保ったSQLiteバックアップを作成する。

世代管理クリーンアップ: 指定保持日数（例: 30日）を超えた古いバックアップファイルを自動削除する。

設定の外部化: ポート番号、DBパス、バックアップ間隔・保持期間・保存先ディレクトリを config.json で可変にする。

4.3 アクセス・パフォーマンス性
同時接続耐性: 社内50人規模（想定同時リクエスト数 2〜3件程度）で十分な応答速度を維持する。

自動起動設定: サーバーPCのスタートアップ登録（.bat スクリプト等）により、PC起動時に自動で常駐を開始できる。

5. データベース設計 (ER図仕様)
コード スニペット
~~~mermaid
erDiagram
    Categories ||--|{ SubCategories : "所有"
    SubCategories ||--|{ SmallCategories : "所有"
    SmallCategories ||--|{ Items : "分類"
    
    Suppliers ||--|{ SupplierItems : "取扱設定"
    Items ||--|{ SupplierItems : "仕入先紐付"

    Items ||--o{ ItemPrices : "価格改定履歴"
    Suppliers ||--o{ ItemPrices : "単価提供"
    
    Items ||--o{ Stock : "保管"
    Warehouses ||--|{ Stock : "配置"
    
    Items ||--o{ StockTransactions : "変動記録"
    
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
    }

    Items {
        string item_id PK "品目コード / SKU (ID)"
        string small_category_id FK "小分類ID"
        string item_name "品名"
        string item_number "型式 / メーカー品番"
        string maker "メーカー"
        string unit "数量単位 (個, 缶, m等)"
        decimal selling_price "現在の売価"
        datetime selling_price_updated_at "売価更新日"
        string notes "補足"
        int reorder_point "発注点"
        boolean is_asset_managed "個体管理フラグ"
    }

    Suppliers {
        string supplier_id PK "仕入先ID (仕入れ元)"
        string supplier_name "仕入先名 / 会社名"
        string contact_person "担当者名"
        string phone "電話番号"
    }

    SupplierItems {
        string supplier_id PK, FK "仕入先ID"
        string item_id PK, FK "品目コード"
        string supplier_part_number "仕入先側品番"
        int lead_time_days "標準納入日数"
        boolean is_primary "メイン仕入先フラグ"
    }

    ItemPrices {
        string price_id PK "単価履歴ID 【新規】"
        string item_id FK "品目コード"
        string supplier_id FK "仕入先ID"
        decimal purchase_price "仕入単価 (仕入値) 【新規】"
        date start_date "適用開始日 【新規】"
        date end_date "適用終了日 【新規】"
        string revision_reason "改定理由 (原材料高騰等) 【新規】"
    }

    Warehouses {
        string warehouse_id PK "倉庫・拠点ID"
        string warehouse_name "倉庫名 / 保管エリア"
    }

    Stock {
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
~~~mermaid
erDiagram
    Categories ||--|{ SubCategories : "所有"
    SubCategories ||--|{ SmallCategories : "所有"
    SmallCategories ||--|{ Items : "分類"
    
    Suppliers ||--|{ SupplierItems : "取扱設定"
    Items ||--|{ SupplierItems : "仕入先紐付"

    Items ||--o{ ItemPrices : "価格改定履歴"
    Suppliers ||--o{ ItemPrices : "単価提供"
    
    Items ||--o{ Stock : "保管"
    Warehouses ||--|{ Stock : "配置"
    
    Items ||--o{ StockTransactions : "変動記録"
    
    Items ||--o{ ManagedAssets : "個体識別"
    Employees ||--o{ ManagedAssets : "貸与"

    Categories {
        string category_id PK "大分類ID"
        string category_name "大分類名"
    }

    SubCategories {
        string sub_category_id PK "中分類ID"
        string category_id FK "大分類ID"
        string sub_category_name "中分類名"
    }

    SmallCategories {
        string small_category_id PK "小分類ID"
        string sub_category_id FK "中分類ID"
        string small_category_name "小分類名"
    }

    Items {
        string item_id PK "品目コード / SKU"
        string small_category_id FK "小分類ID"
        string item_name "品名"
        string item_number "型式 / メーカー品番"
        string maker "メーカー"
        string unit "数量単位"
        decimal selling_price "現在の売価"
        datetime selling_price_updated_at "売価更新日"
        string notes "補足"
        int reorder_point "発注点"
        boolean is_asset_managed "個体管理フラグ"
    }

    Suppliers {
        string supplier_id PK "仕入先ID"
        string supplier_name "仕入先名"
        string contact_person "担当者名"
        string phone "電話番号"
    }

    SupplierItems {
        string supplier_id PK, FK "仕入先ID"
        string item_id PK, FK "品目コード"
        string supplier_part_number "仕入先側品番"
        int lead_time_days "標準納入日数"
        boolean is_primary "メイン仕入先フラグ"
    }

    ItemPrices {
        string price_id PK "単価履歴ID"
        string item_id FK "品目コード"
        string supplier_id FK "仕入先ID"
        decimal purchase_price "仕入単価"
        date start_date "適用開始日"
        date end_date "適用終了日"
        string revision_reason "改定理由"
    }

    Warehouses {
        string warehouse_id PK "倉庫・拠点ID"
        string warehouse_name "倉庫名 / 保管エリア"
    }

    Stock {
        string item_id PK, FK "品目コード"
        string warehouse_id PK, FK "倉庫ID"
        int current_stock "現在庫数"
        string rack_location "棚番"
    }

    StockTransactions {
        string transaction_id PK "入出庫ID"
        string item_id FK "品目コード"
        string warehouse_id FK "倉庫ID"
        string transaction_type "区分 (入庫/出庫/棚卸調整)"
        int quantity "数量 (+ / -)"
        decimal actual_unit_price "確定仕入単価"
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
7. 開発・運用ロードマップ
Phase 1: ローカル基本開発

Go（バックエンドAPI）および Vue 3（フロントエンドUI）の開発環境を構築。

データベースモデルの定義、自動採番および各CRUD APIの実装。

Phase 2: パッケージ化・バックアップ検証

go:embed による Vue 3 ビルド成果物の単一 .exe 統合検証。

config.json 連動の定期自動バックアップおよび旧世代削除ロジックのテスト。

Phase 3: 機能拡張・ローカル検証

在庫アラート画面、ダッシュボード、CSVデータ入出力等の拡張機能を追加・テスト。

Phase 4: 社内サーバー本番展開

運用対象PCへの配置、スタートアップ自動起動設定の適用。

社内ネットワークからのアクセス導線確立および運用導入。

